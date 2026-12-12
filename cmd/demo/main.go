// Comando demo enche um link com 3 mil cliques fictícios dos últimos 30 dias, para ver as estatísticas
// sem esperar visitas de verdade: no computador, todo clique vem de 127.0.0.1, que não tem país.
// Uso, com ATALHO_BANCO definido como no README: go run ./cmd/demo <código do link>
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/RyanBragaJr/atalho/internal/banco"
	"github.com/RyanBragaJr/atalho/internal/links"
)

func main() {
	if err := rodar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func rodar() error {
	if len(os.Args) != 2 || os.Getenv("ATALHO_BANCO") == "" {
		return errors.New("defina ATALHO_BANCO e rode: go run ./cmd/demo <código do link>")
	}
	ctx := context.Background()
	pool, err := banco.Conectar(ctx, os.Getenv("ATALHO_BANCO"))
	if err != nil {
		return err
	}
	defer pool.Close()
	repo := links.NovoRepositorio(pool)
	link, err := repo.Buscar(ctx, os.Args[1])
	if err != nil {
		return err
	}
	cliques := make([]links.CliqueAnonimo, 3000)
	for i := range cliques {
		cliques[i] = ficticio(link.ID)
	}
	if err := repo.SalvarCliques(ctx, cliques); err != nil {
		return err
	}
	fmt.Printf("%d cliques fictícios gravados no link %s\n", len(cliques), os.Args[1])
	return nil
}

var brasilia = time.FixedZone("Brasília", -3*60*60) // sem horário de verão desde 2019: -3h o ano todo

// Repetir um valor numa lista o deixa mais provável: a maioria dos cliques vem de São Paulo e de celular.
var (
	estados      = []string{"São Paulo", "São Paulo", "São Paulo", "Rio de Janeiro", "Rio de Janeiro", "Minas Gerais", "Paraná", "Rio Grande do Sul", "Bahia", "Pernambuco"}
	outrosPaises = []string{"PT", "PT", "US", "AR"}
	dispositivos = []string{"celular", "celular", "celular", "celular", "computador", "computador", "tablet"}
	navegadores  = []string{"Chrome", "Chrome", "Chrome", "Safari", "Safari", "Instagram", "Samsung Internet", "Firefox", "Edge"}
	origens      = []string{"", "", "", "l.instagram.com", "l.instagram.com", "www.linkedin.com", "t.co", "www.google.com"}
)

func ficticio(linkID int64) links.CliqueAnonimo {
	c := links.CliqueAnonimo{
		LinkID:      linkID,
		Em:          horaSorteada(),
		Pais:        "BR",
		Estado:      sortear(estados),
		Dispositivo: sortear(dispositivos),
		Navegador:   sortear(navegadores),
		Origem:      sortear(origens),
		Bot:         rand.N(20) == 0,
		Visitante:   rand.Int64N(60), // poucas pessoas que voltam várias vezes: os visitantes ficam abaixo dos cliques
	}
	if rand.N(10) == 0 {
		c.Pais, c.Estado = sortear(outrosPaises), ""
	}
	return c
}

func sortear(opcoes []string) string { return opcoes[rand.N(len(opcoes))] }

// Peso de 0 a 10 de cada hora do dia (horário de Brasília): pouca gente de madrugada, picos no almoço e à noite.
var pesoDaHora = [24]int{2, 1, 1, 1, 1, 1, 2, 3, 4, 5, 5, 6, 8, 8, 6, 5, 5, 6, 7, 9, 10, 10, 7, 4}

// horaSorteada sorteia um momento dos últimos 30 dias e o aceita com a chance do peso da hora dele.
// Assim nunca sai uma data no futuro, e as horas com peso maior aparecem mais.
func horaSorteada() time.Time {
	for {
		em := time.Now().Add(-rand.N(30 * 24 * time.Hour))
		if rand.N(10) < pesoDaHora[em.In(brasilia).Hour()] {
			return em
		}
	}
}
