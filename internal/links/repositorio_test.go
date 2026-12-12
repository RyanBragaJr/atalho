package links

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/RyanBragaJr/atalho/internal/banco"
)

var tokenHashDeTeste = bytes.Repeat([]byte{7}, 32)

// linkDeTeste cria um link num Postgres de verdade (o do compose, ou o do CI) e o apaga no fim, com os cliques.
// Sem ATALHO_BANCO_TESTE, o teste é pulado.
func linkDeTeste(tb testing.TB) (RepositorioPostgres, Link, string) {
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
	if err := repo.Criar(tb.Context(), codigo, "https://www.fiap.com.br", tokenHashDeTeste, nil); err != nil {
		tb.Fatalf("criar: %v", err)
	}
	tb.Cleanup(func() { // roda antes do pool.Close, porque as limpezas rodam de trás para frente
		if _, err := pool.Exec(context.Background(), `DELETE FROM links WHERE codigo = $1`, codigo); err != nil {
			tb.Errorf("limpar o link de teste: %v", err)
		}
	})
	link, err := repo.Buscar(tb.Context(), codigo)
	if err != nil {
		tb.Fatalf("buscar: %v", err)
	}
	return repo, link, codigo
}

func TestRepositorioPostgres(t *testing.T) {
	repo, link, codigo := linkDeTeste(t)
	ctx := t.Context()

	if err := repo.Criar(ctx, codigo, "https://outro.com", nil, nil); !errors.Is(err, ErrCodigoExiste) {
		t.Errorf("criar código repetido: erro %v, esperado ErrCodigoExiste", err)
	}
	if link.Destino != "https://www.fiap.com.br" || link.ID == 0 || !bytes.Equal(link.TokenHash, tokenHashDeTeste) {
		t.Errorf("buscar: %+v", link)
	}
	if _, err := repo.Buscar(ctx, "inexistente"); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("buscar inexistente: erro %v, esperado ErrNaoEncontrado", err)
	}
	if link.CriadoEm.IsZero() || link.ExpiraEm != nil || link.Desativado {
		t.Errorf("link novo: criado em %v, expira em %v, desativado %v", link.CriadoEm, link.ExpiraEm, link.Desativado)
	}

	if err := repo.Desativar(ctx, codigo); err != nil {
		t.Fatal(err)
	}
	if link, err := repo.Buscar(ctx, codigo); err != nil || !link.Desativado {
		t.Errorf("depois de desativar: %+v, %v", link, err)
	}

	expira := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	outro := codigo[:TamanhoCodigo-1] + "x"
	if outro == codigo {
		outro = codigo[:TamanhoCodigo-1] + "y"
	}
	if err := repo.Criar(ctx, outro, "https://outro.com", nil, &expira); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = repo.pool.Exec(context.Background(), `DELETE FROM links WHERE codigo = $1`, outro) })
	if link, err := repo.Buscar(ctx, outro); err != nil || link.ExpiraEm == nil || !link.ExpiraEm.Equal(expira) {
		t.Errorf("validade: %+v, %v; esperado expirar em %v", link, err, expira)
	}
}

func TestEstatisticasPostgres(t *testing.T) {
	repo, link, _ := linkDeTeste(t)
	ano, mes, dia := time.Now().In(fuso).Date()
	hoje := time.Date(ano, mes, dia, 12, 0, 0, 0, fuso)
	ontem := hoje.AddDate(0, 0, -1)
	clique := func(em time.Time, visitante int64, pais, estado, dispositivo, navegador, origem string, bot bool) CliqueAnonimo {
		return CliqueAnonimo{link.ID, em, pais, estado, dispositivo, navegador, origem, bot, visitante}
	}
	lote := []CliqueAnonimo{
		clique(hoje, 1, "BR", "São Paulo", "celular", "Chrome", "", false),
		clique(hoje, 1, "BR", "São Paulo", "celular", "Chrome", "l.instagram.com", false), // a mesma pessoa voltou
		clique(hoje, 2, "BR", "São Paulo", "computador", "Chrome", "", false),
		clique(ontem, 1, "US", "California", "computador", "Firefox", "", false), // outro dia: conta de novo
		clique(hoje, 3, "", "", "outro", "outro", "", true),
	}
	if err := repo.SalvarCliques(t.Context(), lote); err != nil {
		t.Fatalf("salvar cliques: %v", err)
	}

	obtidas, err := repo.Estatisticas(t.Context(), link.ID)
	if err != nil {
		t.Fatal(err)
	}
	esperadas := Estatisticas{
		Cliques:    4,
		Visitantes: 3, // 2 hoje + 1 ontem
		Bots:       1,
		PorDia: []Dia{
			{ontem.Format(time.DateOnly), 1, 1},
			{hoje.Format(time.DateOnly), 3, 2},
		},
		PorHora:      []Hora{{12, 4}}, // todos ao meio-dia de Brasília; o robô não entra
		Paises:       []Contagem{{"BR", 3}, {"US", 1}},
		Estados:      []Contagem{{"São Paulo, BR", 3}, {"California, US", 1}},
		Dispositivos: []Contagem{{"celular", 2}, {"computador", 2}}, // empate: ordem alfabética
		Navegadores:  []Contagem{{"Chrome", 3}, {"Firefox", 1}},
		Origens:      []Contagem{{"", 3}, {"l.instagram.com", 1}},
	}
	if !reflect.DeepEqual(obtidas, esperadas) {
		t.Errorf("estatísticas:\n obtidas   %+v\n esperadas %+v", obtidas, esperadas)
	}
}

func TestApagarCliquesAntigos(t *testing.T) {
	repo, link, _ := linkDeTeste(t)
	agora := time.Now()
	lote := []CliqueAnonimo{{LinkID: link.ID, Em: agora.AddDate(0, -13, 0)}, {LinkID: link.ID, Em: agora.AddDate(0, -11, 0)}}
	if err := repo.SalvarCliques(t.Context(), lote); err != nil {
		t.Fatal(err)
	}
	apagados, err := repo.ApagarCliquesAntigos(t.Context())
	if err != nil || apagados < 1 {
		t.Fatalf("%d apagados (erro %v), esperado ao menos o de 13 meses", apagados, err)
	}
	var restantes int
	if err := repo.pool.QueryRow(t.Context(), `SELECT count(*) FROM cliques WHERE link_id = $1`, link.ID).Scan(&restantes); err != nil || restantes != 1 {
		t.Errorf("%d cliques restantes (erro %v), esperado só o de 11 meses", restantes, err)
	}
}

// Quanto custa um redirecionamento dentro do servidor, com e sem cache, usando o banco de verdade.
func BenchmarkRedirecionar(b *testing.B) {
	repo, _, codigo := linkDeTeste(b)
	for _, caso := range []struct {
		nome string
		repo Repositorio
	}{{"sem cache", repo}, {"com cache", ComCache(repo)}} {
		b.Run(caso.nome, func(b *testing.B) {
			s, err := NovoServidor(caso.repo, func(Clique) {}, "http://atalho.test", nil)
			if err != nil {
				b.Fatal(err)
			}
			s.limiteRedirecionar = nil // um IP só passaria do limite em 120 pedidos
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
	repo, link, _ := linkDeTeste(b)
	for _, tamanho := range []int{1, 10, 100, 500, 1000, 5000} {
		b.Run(fmt.Sprintf("lote de %d", tamanho), func(b *testing.B) {
			lote := make([]CliqueAnonimo, tamanho)
			for i := range lote {
				lote[i] = CliqueAnonimo{link.ID, time.Now(), "BR", "São Paulo", "celular", "Chrome", "l.instagram.com", false, int64(i)}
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
