package links

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
)

const (
	maxNoCache      = 10_000 // quando enche, sai o código usado há mais tempo (LRU)
	validadeLink    = 10 * time.Minute
	validadeAusente = time.Minute
)

// comCache responde aos códigos já vistos sem consultar o banco.
// shortcut: o cache é deste processo; com mais de um servidor, trocar por um compartilhado (Redis).
type comCache struct {
	Repositorio
	links    *expirable.LRU[string, Link]
	ausentes *expirable.LRU[string, struct{}] // separado: quem chuta códigos não expulsa os links de verdade
}

// ComCache põe um cache em memória na frente do repositório.
func ComCache(repo Repositorio) Repositorio {
	return &comCache{
		Repositorio: repo,
		links:       expirable.NewLRU[string, Link](maxNoCache, nil, validadeLink),
		ausentes:    expirable.NewLRU[string, struct{}](maxNoCache, nil, validadeAusente),
	}
}

func (c *comCache) Criar(ctx context.Context, codigo, destino string, tokenHash []byte, expiraEm *time.Time) error {
	if err := c.Repositorio.Criar(ctx, codigo, destino, tokenHash, expiraEm); err != nil {
		return err
	}
	c.ausentes.Remove(codigo) // alguém pode ter chutado este código antes de ele existir
	return nil
}

// Desativar tira o link do cache na hora: senão ele seguiria redirecionando por até 10 minutos.
func (c *comCache) Desativar(ctx context.Context, codigo string) error {
	if err := c.Repositorio.Desativar(ctx, codigo); err != nil {
		return err
	}
	c.links.Remove(codigo)
	return nil
}

func (c *comCache) Buscar(ctx context.Context, codigo string) (Link, error) {
	if link, ok := c.links.Get(codigo); ok {
		return link, nil
	}
	if _, ok := c.ausentes.Get(codigo); ok {
		return Link{}, ErrNaoEncontrado
	}
	link, err := c.Repositorio.Buscar(ctx, codigo)
	if err == nil {
		c.links.Add(codigo, link)
	} else if errors.Is(err, ErrNaoEncontrado) { // banco fora do ar não é "não existe": esse erro não fica no cache
		c.ausentes.Add(codigo, struct{}{})
	}
	return link, err
}
