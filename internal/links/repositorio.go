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

// Link é o que o redirecionamento e as estatísticas precisam saber.
type Link struct {
	ID        int64
	Destino   string
	TokenHash []byte // SHA-256 do token de gestão; vazio nos links criados antes da fase 3
}

// Repositorio é o que o servidor precisa do banco. Os testes usam uma versão falsa, em memória.
type Repositorio interface {
	Criar(ctx context.Context, codigo, destino string, tokenHash []byte) error
	Buscar(ctx context.Context, codigo string) (Link, error)
	Estatisticas(ctx context.Context, linkID int64) (Estatisticas, error)
}

// RepositorioPostgres guarda os links e os cliques.
type RepositorioPostgres struct{ pool *pgxpool.Pool }

func NovoRepositorio(pool *pgxpool.Pool) RepositorioPostgres { return RepositorioPostgres{pool} }

func (r RepositorioPostgres) Criar(ctx context.Context, codigo, destino string, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO links (codigo, url_destino, token_hash) VALUES ($1, $2, $3)`, codigo, destino, tokenHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation: o código sorteado já existe
		return ErrCodigoExiste
	}
	return err
}

func (r RepositorioPostgres) Buscar(ctx context.Context, codigo string) (Link, error) {
	var link Link
	err := r.pool.QueryRow(ctx, `SELECT id, url_destino, token_hash FROM links WHERE codigo = $1`, codigo).
		Scan(&link.ID, &link.Destino, &link.TokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNaoEncontrado
	}
	return link, err
}

// SalvarCliques grava o lote inteiro com um COPY: uma ida ao banco, e não uma por clique.
func (r RepositorioPostgres) SalvarCliques(ctx context.Context, lote []CliqueAnonimo) error {
	colunas := []string{"link_id", "em", "pais", "estado", "dispositivo", "navegador", "origem", "bot", "visitante"}
	_, err := r.pool.CopyFrom(ctx, pgx.Identifier{"cliques"}, colunas, pgx.CopyFromSlice(len(lote), func(i int) ([]any, error) {
		c := lote[i]
		return []any{c.LinkID, c.Em, c.Pais, c.Estado, c.Dispositivo, c.Navegador, c.Origem, c.Bot, c.Visitante}, nil
	}))
	return err
}

// ApagarCliquesAntigos cumpre a retenção: clique com mais de 12 meses sai do banco.
// shortcut: um DELETE só, que lê a tabela inteira; com milhões de cliques, criar um índice em em e apagar aos poucos.
func (r RepositorioPostgres) ApagarCliquesAntigos(ctx context.Context) (int64, error) {
	resultado, err := r.pool.Exec(ctx, `DELETE FROM cliques WHERE em < now() - interval '12 months'`)
	return resultado.RowsAffected(), err
}
