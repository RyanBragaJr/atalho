package links

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

// repoFalso guarda os links num map, para testar o servidor sem banco.
type repoFalso struct {
	links    map[string]string
	tokens   map[string][]byte // código -> SHA-256 do token
	colisoes int               // quantas vezes Criar responde "código já existe" antes de aceitar
	falha    error             // se não for nil, toda operação falha com ele
	buscas   int
	cliques  []Clique
}

const idFalso = 42 // todo link do repoFalso tem este id

var estatisticasFalsas = Estatisticas{Cliques: 7, Visitantes: 5}

func novoRepoFalso() *repoFalso {
	return &repoFalso{links: map[string]string{}, tokens: map[string][]byte{}}
}

func (r *repoFalso) Criar(_ context.Context, codigo, destino string, tokenHash []byte) error {
	if r.falha != nil {
		return r.falha
	}
	if r.colisoes > 0 {
		r.colisoes--
		return ErrCodigoExiste
	}
	r.links[codigo] = destino
	r.tokens[codigo] = tokenHash
	return nil
}

func (r *repoFalso) Buscar(_ context.Context, codigo string) (Link, error) {
	r.buscas++
	if r.falha != nil {
		return Link{}, r.falha
	}
	destino, ok := r.links[codigo]
	if !ok {
		return Link{}, ErrNaoEncontrado
	}
	return Link{ID: idFalso, Destino: destino, TokenHash: r.tokens[codigo]}, nil
}

func (r *repoFalso) Estatisticas(_ context.Context, linkID int64) (Estatisticas, error) {
	if linkID != idFalso {
		return Estatisticas{}, errors.New("link errado")
	}
	return estatisticasFalsas, nil
}

func (r *repoFalso) registrar(c Clique) { r.cliques = append(r.cliques, c) }

func pedir(t *testing.T, repo *repoFalso, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	return enviar(t, repo, httptest.NewRequest(metodo, caminho, strings.NewReader(corpo)))
}

func enviar(t *testing.T, repo *repoFalso, pedido *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	s, err := NovoServidor(repo, repo.registrar, "http://atalho.test")
	if err != nil {
		t.Fatal(err)
	}
	resposta := httptest.NewRecorder()
	s.Rotas().ServeHTTP(resposta, pedido)
	return resposta
}

func criarLink(t *testing.T, repo *repoFalso) linkCriado {
	t.Helper()
	resposta := pedir(t, repo, "POST", "/api/links", `{"url": "https://www.fiap.com.br"}`)
	if resposta.Code != http.StatusCreated {
		t.Fatalf("status %d, esperado 201: %s", resposta.Code, resposta.Body)
	}
	var criado linkCriado
	if err := json.NewDecoder(resposta.Body).Decode(&criado); err != nil {
		t.Fatal(err)
	}
	return criado
}

func TestCriarLink(t *testing.T) {
	repo := novoRepoFalso()
	criado := criarLink(t, repo)
	if !codigoValido(criado.Codigo) || criado.LinkCurto != "http://atalho.test/"+criado.Codigo {
		t.Errorf("resposta estranha: %+v", criado)
	}
	if repo.links[criado.Codigo] != "https://www.fiap.com.br" {
		t.Errorf("o link não foi salvo: %v", repo.links)
	}
	hash := sha256.Sum256([]byte(criado.Token))
	if len(criado.Token) < 20 || !bytes.Equal(repo.tokens[criado.Codigo], hash[:]) {
		t.Errorf("token %q; o banco tem de guardar só o SHA-256 dele", criado.Token)
	}
}

func TestCriarRecusa(t *testing.T) {
	casos := []struct {
		nome, corpo string
		status      int
	}{
		{"JSON quebrado", `{"url":`, http.StatusBadRequest},
		{"URL proibida", `{"url": "javascript:alert(1)"}`, http.StatusBadRequest},
		{"sem URL", `{}`, http.StatusBadRequest},
		{"corpo grande demais", `{"url": "https://a.com/` + strings.Repeat("a", maxCorpo) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, c := range casos {
		if resposta := pedir(t, novoRepoFalso(), "POST", "/api/links", c.corpo); resposta.Code != c.status {
			t.Errorf("%s: status %d, esperado %d", c.nome, resposta.Code, c.status)
		}
	}
}

func TestCriarSorteiaDeNovoQuandoCodigoExiste(t *testing.T) {
	repo := novoRepoFalso()
	repo.colisoes = MaxTentativas - 1 // a última tentativa dá certo
	if resposta := pedir(t, repo, "POST", "/api/links", `{"url": "https://exemplo.com"}`); resposta.Code != http.StatusCreated {
		t.Errorf("com %d colisões: status %d, esperado 201", repo.colisoes, resposta.Code)
	}

	repo = novoRepoFalso()
	repo.colisoes = MaxTentativas // todas as tentativas colidem
	if resposta := pedir(t, repo, "POST", "/api/links", `{"url": "https://exemplo.com"}`); resposta.Code != http.StatusInternalServerError {
		t.Errorf("com todas as tentativas colidindo: status %d, esperado 500", resposta.Code)
	}
}

func TestRedirecionar(t *testing.T) {
	codigo := strings.Repeat(string(alfabeto[1]), TamanhoCodigo)
	outro := strings.Repeat(string(alfabeto[2]), TamanhoCodigo)
	repo := novoRepoFalso()
	repo.links[codigo] = "https://www.fiap.com.br"

	resposta := pedir(t, repo, "GET", "/"+codigo, "")
	if resposta.Code != http.StatusFound || resposta.Header().Get("Location") != "https://www.fiap.com.br" {
		t.Errorf("esperado 302 para o destino, veio %d %q", resposta.Code, resposta.Header().Get("Location"))
	}
	if resposta := pedir(t, repo, "GET", "/"+outro, ""); resposta.Code != http.StatusNotFound {
		t.Errorf("código inexistente: status %d, esperado 404", resposta.Code)
	}

	repo.buscas = 0
	if resposta := pedir(t, repo, "GET", "/favicon.ico", ""); resposta.Code != http.StatusNotFound || repo.buscas != 0 {
		t.Errorf("formato inválido: status %d e %d buscas no banco, esperado 404 e nenhuma", resposta.Code, repo.buscas)
	}

	repo.falha = errors.New("banco fora do ar")
	if resposta := pedir(t, repo, "GET", "/"+codigo, ""); resposta.Code != http.StatusInternalServerError {
		t.Errorf("banco com erro: status %d, esperado 500", resposta.Code)
	}

	if len(repo.cliques) != 1 || repo.cliques[0].LinkID != idFalso || repo.cliques[0].Em.IsZero() {
		t.Errorf("cliques %+v, esperado só o do redirecionamento que deu certo", repo.cliques)
	}
}

func TestCliqueLevaIPECabecalhosCortados(t *testing.T) {
	codigo := strings.Repeat(string(alfabeto[1]), TamanhoCodigo)
	repo := novoRepoFalso()
	repo.links[codigo] = "https://www.fiap.com.br"
	pedido := httptest.NewRequest("GET", "/"+codigo, nil)
	pedido.RemoteAddr = "[::ffff:200.147.67.142]:51000" // IPv4 escrito como IPv6, como chega em alguns servidores
	pedido.Header.Set("User-Agent", strings.Repeat("a", 5000))
	pedido.Header.Set("Referer", "https://www.instagram.com/")
	enviar(t, repo, pedido)

	if len(repo.cliques) != 1 {
		t.Fatalf("%d cliques, esperado 1", len(repo.cliques))
	}
	c := repo.cliques[0]
	if c.IP != netip.MustParseAddr("200.147.67.142") || len(c.UserAgent) != maxCabecalho || c.Origem != "https://www.instagram.com/" {
		t.Errorf("IP %v, User-Agent de %d bytes e origem %q", c.IP, len(c.UserAgent), c.Origem)
	}
}

func TestHeadRedirecionaSemContarClique(t *testing.T) {
	codigo := strings.Repeat(string(alfabeto[1]), TamanhoCodigo)
	repo := novoRepoFalso()
	repo.links[codigo] = "https://www.fiap.com.br"
	if resposta := pedir(t, repo, "HEAD", "/"+codigo, ""); resposta.Code != http.StatusFound || len(repo.cliques) != 0 {
		t.Errorf("status %d e %d cliques, esperado 302 e nenhum", resposta.Code, len(repo.cliques))
	}
}

func TestEstatisticasPedemOToken(t *testing.T) {
	repo := novoRepoFalso()
	criado := criarLink(t, repo)
	antigo := strings.Repeat(string(alfabeto[1]), TamanhoCodigo)
	repo.links[antigo] = "https://exemplo.com" // link da fase 2: não tem token
	inexistente := strings.Repeat(string(alfabeto[2]), TamanhoCodigo)

	casos := []struct {
		nome, codigo, autorizacao string
		status                    int
	}{
		{"sem token", criado.Codigo, "", http.StatusUnauthorized},
		{"token errado", criado.Codigo, "Bearer " + criado.Token + "x", http.StatusUnauthorized},
		{"token sem Bearer", criado.Codigo, criado.Token, http.StatusUnauthorized},
		{"link antigo, sem token", antigo, "Bearer ", http.StatusUnauthorized},
		{"código inexistente", inexistente, "Bearer " + criado.Token, http.StatusNotFound},
		{"token certo", criado.Codigo, "Bearer " + criado.Token, http.StatusOK},
	}
	for _, c := range casos {
		pedido := httptest.NewRequest("GET", "/api/links/"+c.codigo+"/estatisticas", nil)
		pedido.Header.Set("Authorization", c.autorizacao)
		resposta := enviar(t, repo, pedido)
		if resposta.Code != c.status {
			t.Errorf("%s: status %d, esperado %d", c.nome, resposta.Code, c.status)
		}
		if c.status == http.StatusOK {
			var recebidas Estatisticas
			err := json.NewDecoder(resposta.Body).Decode(&recebidas)
			if err != nil || recebidas.Cliques != estatisticasFalsas.Cliques || resposta.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s: %+v (%v), Cache-Control %q", c.nome, recebidas, err, resposta.Header().Get("Cache-Control"))
			}
		}
	}
}
