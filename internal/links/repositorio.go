package links

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCodigoExiste  = errors.New("código já existe")
	ErrNaoEncontrado = errors.New("link não encontrado")
)

// Link é o que o redirecionamento precisa saber: para onde ir e a quem somar o clique.
type Link struct {
	ID      int64
	Destino string
}

// Repositorio é o que o servidor precisa do banco. Os testes usam uma versão falsa, em memória.
type Repositorio interface {
	Criar(ctx context.Context, codigo, destino string) error
	Buscar(ctx context.Context, codigo string) (Link, error)
}

// RepositorioPostgres guarda os links e os cliques.
type RepositorioPostgres struct{ pool *pgxpool.Pool }

func NovoRepositorio(pool *pgxpool.Pool) RepositorioPostgres { return RepositorioPostgres{pool} }

func (r RepositorioPostgres) Criar(ctx context.Context, codigo, destino string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO links (codigo, url_destino) VALUES ($1, $2)`, codigo, destino)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation: o código sorteado já existe
		return ErrCodigoExiste
	}
	return err
}

func (r RepositorioPostgres) Buscar(ctx context.Context, codigo string) (Link, error) {
	var link Link
	err := r.pool.QueryRow(ctx, `SELECT id, url_destino FROM links WHERE codigo = $1`, codigo).Scan(&link.ID, &link.Destino)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNaoEncontrado
	}
	return link, err
}

// SalvarCliques grava o lote inteiro com um COPY: uma ida ao banco, e não uma por clique.
func (r RepositorioPostgres) SalvarCliques(ctx context.Context, lote []Clique) error {
	_, err := r.pool.CopyFrom(ctx, pgx.Identifier{"cliques"}, []string{"link_id", "em"},
		pgx.CopyFromSlice(len(lote), func(i int) ([]any, error) { return []any{lote[i].LinkID, lote[i].Em}, nil }))
	return err
}
