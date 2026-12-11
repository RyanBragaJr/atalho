package links

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestLimitadorDeixaARajadaEDepoisBarra(t *testing.T) {
	l := novoLimitador(10) // 10 por minuto: uma ficha volta a cada 6 segundos
	ip := netip.MustParseAddr("200.147.67.142")
	agora := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

	for i := range 10 {
		if ok, _ := l.permitir(ip, agora); !ok {
			t.Fatalf("o pedido %d da rajada foi barrado", i+1)
		}
	}
	ok, espera := l.permitir(ip, agora)
	if ok || espera != 6*time.Second {
		t.Errorf("11º pedido: ok %v, espera %v; esperado barrar por 6s", ok, espera)
	}
	if ok, _ := l.permitir(netip.MustParseAddr("200.147.67.143"), agora); !ok {
		t.Error("outro IP pagou pelo primeiro")
	}
	if ok, _ := l.permitir(ip, agora.Add(6*time.Second)); !ok {
		t.Error("depois de 6 segundos, uma ficha devia ter voltado")
	}
}

func TestFaxinaEsqueceSoBaldeCheio(t *testing.T) {
	l := novoLimitador(10)
	agora := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	calmo, apressado := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")
	l.permitir(calmo, agora)
	for range 10 {
		l.permitir(apressado, agora.Add(50*time.Second))
	}
	// Um minuto e pouco depois: o calmo já encheu o balde de novo; o apressado, não
	l.permitir(netip.MustParseAddr("192.0.2.3"), agora.Add(61*time.Second))
	if _, ok := l.baldes[calmo]; ok {
		t.Error("o balde cheio continuou na memória")
	}
	if _, ok := l.baldes[apressado]; !ok {
		t.Error("a faxina apagou um balde pela metade: o apressado ganharia fichas de graça")
	}
}

func TestChaveDoIP(t *testing.T) {
	mesma := func(a, b string) bool {
		return chaveDoIP(netip.MustParseAddr(a)) == chaveDoIP(netip.MustParseAddr(b))
	}
	if mesma("200.147.67.142", "200.147.67.143") {
		t.Error("dois IPv4 vizinhos caíram no mesmo balde")
	}
	if !mesma("2804:14c:65:1::1", "2804:14c:65:1:ffff:ffff:ffff:ffff") {
		t.Error("dois IPv6 do mesmo /64 caíram em baldes diferentes: dá para fugir do limite trocando de IP")
	}
	if mesma("2804:14c:65:1::1", "2804:14d:0:1::1") {
		t.Error("dois IPv6 de provedores diferentes caíram no mesmo balde")
	}
}

func TestLimiteResponde429(t *testing.T) {
	repo := novoRepoFalso()
	s, err := NovoServidor(repo, repo.registrar, "http://atalho.test", nil)
	if err != nil {
		t.Fatal(err)
	}
	rotas := s.Rotas()
	criar := func() *httptest.ResponseRecorder {
		resposta := httptest.NewRecorder()
		rotas.ServeHTTP(resposta, httptest.NewRequest("POST", "/api/links", strings.NewReader(`{"url": "https://exemplo.com"}`)))
		return resposta
	}
	for i := range limiteCriar {
		if resposta := criar(); resposta.Code != http.StatusCreated {
			t.Fatalf("criação %d: status %d", i+1, resposta.Code)
		}
	}
	resposta := criar()
	if resposta.Code != http.StatusTooManyRequests || resposta.Header().Get("Retry-After") != "6" {
		t.Errorf("passou do limite: status %d, Retry-After %q; esperado 429 e 6", resposta.Code, resposta.Header().Get("Retry-After"))
	}
	if len(repo.links) != limiteCriar {
		t.Errorf("%d links no banco, esperado %d", len(repo.links), limiteCriar)
	}

	// Cada limite tem o seu balde: quem criou demais ainda consegue clicar
	var codigo string
	for c := range repo.links {
		codigo = c
	}
	clique := httptest.NewRecorder()
	rotas.ServeHTTP(clique, httptest.NewRequest("GET", "/"+codigo, nil))
	if clique.Code != http.StatusFound {
		t.Errorf("redirecionar depois do limite de criação: status %d", clique.Code)
	}
}

func BenchmarkLimitador(b *testing.B) {
	l := novoLimitador(limiteRedirecionar)
	agora := time.Now()
	ips := make([]netip.Addr, 1000)
	for i := range ips {
		ips[i] = netip.AddrFrom4([4]byte{200, 147, byte(i >> 8), byte(i)})
	}
	i := 0
	for b.Loop() {
		l.permitir(ips[i%len(ips)], agora)
		i++
	}
}
