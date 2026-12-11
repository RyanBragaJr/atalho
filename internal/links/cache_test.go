package links

import (
	"errors"
	"testing"
)

func TestCacheConsultaOBancoUmaVezSo(t *testing.T) {
	repo := novoRepoFalso()
	repo.links["abc"] = "https://exemplo.com"
	cache := ComCache(repo)
	for range 3 {
		link, err := cache.Buscar(t.Context(), "abc")
		if err != nil || link.ID != idFalso || link.Destino != "https://exemplo.com" {
			t.Fatalf("buscar: %+v, %v", link, err)
		}
	}
	if repo.buscas != 1 {
		t.Errorf("%d consultas ao banco, esperado 1", repo.buscas)
	}
}

func TestCacheLembraQueNaoExisteAteSerCriado(t *testing.T) {
	repo := novoRepoFalso()
	cache := ComCache(repo)
	for range 3 {
		if _, err := cache.Buscar(t.Context(), "abc"); !errors.Is(err, ErrNaoEncontrado) {
			t.Fatalf("erro %v, esperado ErrNaoEncontrado", err)
		}
	}
	if repo.buscas != 1 {
		t.Errorf("%d consultas ao banco, esperado 1", repo.buscas)
	}

	if err := cache.Criar(t.Context(), "abc", "https://exemplo.com", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Buscar(t.Context(), "abc"); err != nil {
		t.Errorf("o link recém-criado continuou como inexistente: %v", err)
	}
}

func TestCacheNaoGuardaErroDoBanco(t *testing.T) {
	repo := novoRepoFalso()
	repo.links["abc"] = "https://exemplo.com"
	repo.falha = errors.New("banco fora do ar")
	cache := ComCache(repo)
	if _, err := cache.Buscar(t.Context(), "abc"); !errors.Is(err, repo.falha) {
		t.Fatalf("erro %v, esperado o do banco", err)
	}
	repo.falha = nil
	if _, err := cache.Buscar(t.Context(), "abc"); err != nil {
		t.Errorf("o banco voltou, mas o cache repetiu o erro: %v", err)
	}
}

func TestCacheEsqueceLinkDesativado(t *testing.T) {
	repo := novoRepoFalso()
	repo.links["abc"] = "https://exemplo.com"
	cache := ComCache(repo)
	if _, err := cache.Buscar(t.Context(), "abc"); err != nil { // agora o link está no cache
		t.Fatal(err)
	}
	if err := cache.Desativar(t.Context(), "abc"); err != nil {
		t.Fatal(err)
	}
	if link, err := cache.Buscar(t.Context(), "abc"); err != nil || !link.Desativado {
		t.Errorf("depois de desativar: %+v, %v; o cache seguia com a cópia antiga", link, err)
	}
}
