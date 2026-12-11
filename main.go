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

	repo := links.NovoRepositorio(pool)
	fila := links.NovaFila(repo.SalvarCliques)
	defer fila.Fechar() // os defer rodam de trás para frente: grava o que sobrou e só depois fecha o pool

	servidor, err := links.NovoServidor(links.ComCache(repo), fila.Registrar, urlBase)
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

func valorOu(valor, padrao string) string {
	if valor == "" {
		return padrao
	}
	return valor
}
