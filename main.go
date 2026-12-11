// Comando atalho: encurtador de URL com analytics.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RyanBragaJr/atalho/internal/banco"
	"github.com/RyanBragaJr/atalho/internal/links"
	"github.com/RyanBragaJr/atalho/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := rodar(); err != nil {
		slog.Error("o atalho parou com erro", "erro", err)
		os.Exit(1)
	}
}

func rodar() error {
	urlBanco := os.Getenv("ATALHO_BANCO")
	if urlBanco == "" {
		return errors.New("defina ATALHO_BANCO, ex.: postgres://atalho:atalho@127.0.0.1:5442/atalho")
	}
	endereco := valorOu(os.Getenv("ATALHO_ENDERECO"), ":8080")
	urlBase := valorOu(os.Getenv("ATALHO_URL_BASE"), "http://127.0.0.1:8092")

	// Ctrl+C ou docker stop cancelam este contexto.
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	pool, err := banco.Conectar(ctx, urlBanco)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := banco.Migrar(ctx, pool); err != nil {
		return err
	}

	geo, err := links.AbrirGeo(os.Getenv("ATALHO_GEOIP"))
	if err != nil { // sem o arquivo da DB-IP o atalho funciona, só não sabe de que país veio o clique
		slog.Warn("sem geolocalização; baixe o arquivo com go run ./cmd/geoip", "erro", err)
	}
	anonimizador := links.NovoAnonimizador(geo)
	repo := links.NovoRepositorio(pool)
	fila := links.NovaFila(func(ctx context.Context, lote []links.Clique) error {
		return repo.SalvarCliques(ctx, anonimizador.Anonimizar(lote))
	})
	defer fila.Fechar() // os defer rodam de trás para frente: grava o que sobrou e só depois fecha o pool
	go apagarCliquesAntigos(ctx, repo)

	servidor, err := links.NovoServidor(links.ComCache(repo), fila.Registrar, urlBase, web.Site())
	if err != nil {
		return err
	}
	httpSrv := &http.Server{
		Addr:              endereco,
		Handler:           servidor.Rotas(),
		ReadHeaderTimeout: 5 * time.Second, // contra Slowloris: cabeçalho enviado aos pouquinhos
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	erros := make(chan error, 1)
	go func() { erros <- httpSrv.ListenAndServe() }()
	slog.Info("atalho no ar", "endereco", endereco, "url_base", urlBase)

	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
	}
	slog.Info("desligando")
	desligar, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	return httpSrv.Shutdown(desligar) // termina as requisições em andamento antes de sair
}

// apagarCliquesAntigos cumpre a retenção de 12 meses: roda ao ligar e depois uma vez por dia.
func apagarCliquesAntigos(ctx context.Context, repo links.RepositorioPostgres) {
	for {
		apagados, err := repo.ApagarCliquesAntigos(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("apagar cliques antigos", "erro", err)
		} else if apagados > 0 {
			slog.Info("cliques com mais de 12 meses apagados", "cliques", apagados)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

func valorOu(valor, padrao string) string {
	if valor == "" {
		return padrao
	}
	return valor
}
