// Package banco abre a conexão com o PostgreSQL e aplica as migrações.
package banco

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// As migrações vão dentro do binário, então a imagem Docker não precisa dos arquivos .sql.
//
//go:embed migracoes/*.sql
var migracoes embed.FS

// Conectar abre o pool de conexões e confere se o banco responde.
func Conectar(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("abrir pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("banco não respondeu: %w", err)
	}
	return pool, nil
}

// Migrar aplica as migrações que ainda faltam. O goose guarda quais já rodaram numa tabela própria.
func Migrar(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool) // fechar este *sql.DB não fecha o pool
	defer db.Close()

	pasta, err := fs.Sub(migracoes, "migracoes")
	if err != nil {
		return err
	}
	provedor, err := goose.NewProvider(goose.DialectPostgres, db, pasta)
	if err != nil {
		return fmt.Errorf("preparar migrações: %w", err)
	}
	if _, err := provedor.Up(ctx); err != nil {
		return fmt.Errorf("aplicar migrações: %w", err)
	}
	return nil
}
