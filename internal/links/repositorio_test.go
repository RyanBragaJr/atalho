package links

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/RyanBragaJr/atalho/internal/banco"
)

// linkDeTeste cria um link num Postgres de verdade (o do compose, ou o do CI) e o apaga no fim, com os cliques.
// Sem ATALHO_BANCO_TESTE, o teste é pulado.
func linkDeTeste(tb testing.TB) (RepositorioPostgres, string) {
	tb.Helper()
	urlBanco := os.Getenv("ATALHO_BANCO_TESTE")
	if urlBanco == "" {
		tb.Skip("defina ATALHO_BANCO_TESTE para testar com um Postgres de verdade")
	}
	pool, err := banco.Conectar(tb.Context(), urlBanco)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(pool.Close)
	if err := banco.Migrar(tb.Context(), pool); err != nil {
		tb.Fatal(err)
	}
	codigo, err := gerarCodigo()
	if err != nil {
		tb.Fatal(err)
	}
	repo := NovoRepositorio(pool)
	if err := repo.Criar(tb.Context(), codigo, "https://www.fiap.com.br"); err != nil {
		tb.Fatalf("criar: %v", err)
	}
	tb.Cleanup(func() { // roda antes do pool.Close, porque as limpezas rodam de trás para frente
		if _, err := pool.Exec(context.Background(), `DELETE FROM links WHERE codigo = $1`, codigo); err != nil {
			tb.Errorf("limpar o link de teste: %v", err)
		}
	})
	return repo, codigo
}

func TestRepositorioPostgres(t *testing.T) {
	repo, codigo := linkDeTeste(t)
	ctx := t.Context()

	if err := repo.Criar(ctx, codigo, "https://outro.com"); !errors.Is(err, ErrCodigoExiste) {
		t.Errorf("criar código repetido: erro %v, esperado ErrCodigoExiste", err)
	}
	link, err := repo.Buscar(ctx, codigo)
	if err != nil || link.Destino != "https://www.fiap.com.br" || link.ID == 0 {
		t.Errorf("buscar: %+v, %v", link, err)
	}
	if _, err := repo.Buscar(ctx, "inexistente"); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("buscar inexistente: erro %v, esperado ErrNaoEncontrado", err)
	}

	// O Postgres guarda microssegundos; o relógio do Go tem nanossegundos.
	em := time.Now().Truncate(time.Microsecond)
	if err := repo.SalvarCliques(ctx, []Clique{{link.ID, em}, {link.ID, em.Add(time.Second)}}); err != nil {
		t.Fatalf("salvar cliques: %v", err)
	}
	var total int
	var primeiro time.Time
	err = repo.pool.QueryRow(ctx, `SELECT count(*), min(em) FROM cliques WHERE link_id = $1`, link.ID).Scan(&total, &primeiro)
	if err != nil || total != 2 || !primeiro.Equal(em) {
		t.Errorf("%d cliques, o primeiro em %v (erro %v); esperado 2, o primeiro em %v", total, primeiro, err, em)
	}
}

// Quanto custa um redirecionamento dentro do servidor, com e sem cache, usando o banco de verdade.
func BenchmarkRedirecionar(b *testing.B) {
	repo, codigo := linkDeTeste(b)
	for _, caso := range []struct {
		nome string
		repo Repositorio
	}{{"sem cache", repo}, {"com cache", ComCache(repo)}} {
		b.Run(caso.nome, func(b *testing.B) {
			s, err := NovoServidor(caso.repo, func(Clique) {}, "http://atalho.test")
			if err != nil {
				b.Fatal(err)
			}
			rotas := s.Rotas()
			for b.Loop() {
				resposta := httptest.NewRecorder()
				rotas.ServeHTTP(resposta, httptest.NewRequest("GET", "/"+codigo, nil))
				if resposta.Code != http.StatusFound {
					b.Fatalf("status %d", resposta.Code)
				}
			}
		})
	}
}

// Quanto custa gravar cada clique conforme o tamanho do lote. Foi a base para escolher tamanhoLote.
func BenchmarkSalvarCliques(b *testing.B) {
	repo, codigo := linkDeTeste(b)
	link, err := repo.Buscar(b.Context(), codigo)
	if err != nil {
		b.Fatal(err)
	}
	for _, tamanho := range []int{1, 10, 100, 500, 1000, 5000} {
		b.Run(fmt.Sprintf("lote de %d", tamanho), func(b *testing.B) {
			lote := make([]Clique, tamanho)
			for i := range lote {
				lote[i] = Clique{link.ID, time.Now()}
			}
			for b.Loop() {
				if err := repo.SalvarCliques(b.Context(), lote); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N*tamanho), "µs/clique")
		})
	}
}
