package links

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/RyanBragaJr/atalho/internal/banco"
)

// Roda contra um Postgres de verdade (o do compose, ou o do CI). Sem ATALHO_BANCO_TESTE, é pulado.
func TestRepositorioPostgres(t *testing.T) {
	urlBanco := os.Getenv("ATALHO_BANCO_TESTE")
	if urlBanco == "" {
		t.Skip("defina ATALHO_BANCO_TESTE para testar com um Postgres de verdade")
	}
	ctx := t.Context()
	pool, err := banco.Conectar(ctx, urlBanco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := banco.Migrar(ctx, pool); err != nil {
		t.Fatal(err)
	}

	repo := NovoRepositorio(pool)
	codigo, err := gerarCodigo()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // roda antes do pool.Close, porque as limpezas rodam de trás para frente
		_, _ = pool.Exec(context.Background(), `DELETE FROM links WHERE codigo = $1`, codigo)
	})

	if err := repo.Criar(ctx, codigo, "https://www.fiap.com.br"); err != nil {
		t.Fatalf("criar: %v", err)
	}
	if err := repo.Criar(ctx, codigo, "https://outro.com"); !errors.Is(err, ErrCodigoExiste) {
		t.Errorf("criar código repetido: erro %v, esperado ErrCodigoExiste", err)
	}
	destino, err := repo.Buscar(ctx, codigo)
	if err != nil || destino != "https://www.fiap.com.br" {
		t.Errorf("buscar: %q, %v", destino, err)
	}
	if _, err := repo.Buscar(ctx, "inexistente"); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("buscar inexistente: erro %v, esperado ErrNaoEncontrado", err)
	}
}
