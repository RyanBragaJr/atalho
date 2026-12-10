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

// Repositorio é o que o servidor precisa do banco. Os testes usam uma versão falsa, em memória.
type Repositorio interface {
	Criar(ctx context.Context, codigo, destino string) error
	Buscar(ctx context.Context, codigo string) (destino string, err error)
}

type repositorioPostgres struct{ pool *pgxpool.Pool }

func NovoRepositorio(pool *pgxpool.Pool) Repositorio { return repositorioPostgres{pool} }

func (r repositorioPostgres) Criar(ctx context.Context, codigo, destino string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO links (codigo, url_destino) VALUES ($1, $2)`, codigo, destino)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation: o código sorteado já existe
		return ErrCodigoExiste
	}
	return err
}

func (r repositorioPostgres) Buscar(ctx context.Context, codigo string) (string, error) {
	var destino string
	err := r.pool.QueryRow(ctx, `SELECT url_destino FROM links WHERE codigo = $1`, codigo).Scan(&destino)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrado
	}
	return destino, err
}
