package links

import (
	"errors"
	"io/fs"
	"net/netip"
	"testing"
	"time"
)

func TestVisitanteSoSeRepeteNoMesmoDia(t *testing.T) {
	a := NovoAnonimizador(nil)
	manha := time.Date(2026, 12, 11, 9, 0, 0, 0, fuso)
	base := Clique{LinkID: 1, Em: manha, IP: netip.MustParseAddr("200.147.67.142"), UserAgent: uaIPhone}
	primeiro := a.visitante(base)

	mesmaPessoa := base
	mesmaPessoa.Em = manha.Add(14 * time.Hour) // 23h, ainda no mesmo dia em Brasília (já é amanhã em UTC)
	if a.visitante(mesmaPessoa) != primeiro {
		t.Error("a mesma pessoa no mesmo dia virou outro visitante")
	}

	outroLink, outroIP, outroAparelho, amanha := base, base, base, base
	outroLink.LinkID = 2
	outroIP.IP = netip.MustParseAddr("200.147.67.143")
	outroAparelho.UserAgent = uaAndroid
	amanha.Em = manha.AddDate(0, 0, 1)
	for nome, c := range map[string]Clique{"outro link": outroLink, "outro IP": outroIP, "outro aparelho": outroAparelho, "dia seguinte": amanha} {
		if a.visitante(c) == primeiro {
			t.Errorf("%s: deu o mesmo visitante", nome)
		}
	}
	if a.visitante(base) == primeiro {
		t.Error("voltou a ontem e reaproveitou o sal velho: ele devia ter sido descartado")
	}
}

func TestDominioDeOrigem(t *testing.T) {
	casos := map[string]string{
		"https://www.Instagram.com/p/abc?utm=1": "www.instagram.com",
		"android-app://com.google.android.gm/":  "com.google.android.gm",
		"":                                      "",
		"não é url %zz":                         "",
		"http://ex\xffemplo.com/":               "", // byte inválido: não vira "ex�emplo.com" no banco
	}
	for referer, esperado := range casos {
		if obtido := dominioDeOrigem(referer); obtido != esperado {
			t.Errorf("%q: %q, esperado %q", referer, obtido, esperado)
		}
	}
}

func TestAnonimizarNaoGuardaIPNemUserAgent(t *testing.T) {
	agora := time.Now()
	lote := []Clique{{LinkID: 9, Em: agora, IP: netip.MustParseAddr("127.0.0.1"), UserAgent: uaWhatsApp, Origem: "https://t.co/x"}}
	obtido := NovoAnonimizador(nil).Anonimizar(lote)[0]
	obtido.Visitante = 0 // é sorteado; o teste acima cuida dele
	esperado := CliqueAnonimo{LinkID: 9, Em: agora, Dispositivo: "outro", Navegador: "outro", Origem: "t.co", Bot: true}
	if obtido != esperado {
		t.Errorf("%+v, esperado %+v", obtido, esperado)
	}
}

// geoDeTeste abre o arquivo baixado com go run ./cmd/geoip. Sem ele (no CI, por exemplo), o teste é pulado.
func geoDeTeste(tb testing.TB) *Geo {
	tb.Helper()
	geo, err := AbrirGeo("../../dados/dbip-city-lite.mmdb")
	if errors.Is(err, fs.ErrNotExist) {
		tb.Skip("sem o arquivo da DB-IP: rode go run ./cmd/geoip")
	}
	if err != nil {
		tb.Fatal(err)
	}
	return geo
}

func TestLocalizar(t *testing.T) {
	geo := geoDeTeste(t)
	if pais, estado := geo.Localizar(netip.MustParseAddr("8.8.8.8")); pais != "US" || estado == "" {
		t.Errorf("8.8.8.8: %q, %q; esperado US e algum estado", pais, estado)
	}
	for _, ip := range []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("192.168.0.1"), {}} {
		if pais, estado := geo.Localizar(ip); pais != "" || estado != "" {
			t.Errorf("%v: %q, %q; rede interna não tem país", ip, pais, estado)
		}
	}
	var semArquivo *Geo
	if pais, _ := semArquivo.Localizar(netip.MustParseAddr("8.8.8.8")); pais != "" {
		t.Errorf("sem o arquivo, deu país %q", pais)
	}
}

// Quanto a goroutine da fila gasta para anonimizar cada clique, já com a consulta de país e estado.
func BenchmarkAnonimizar(b *testing.B) {
	a := NovoAnonimizador(geoDeTeste(b))
	lote := make([]Clique, tamanhoLote)
	for i := range lote {
		lote[i] = Clique{LinkID: 1, Em: time.Now(), IP: netip.AddrFrom4([4]byte{200, 147, 67, byte(i)}), UserAgent: uaAndroid, Origem: "https://www.instagram.com/"}
	}
	for b.Loop() {
		a.Anonimizar(lote)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(lote))/1000, "µs/clique")
}
