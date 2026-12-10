package links

import (
	"net/url"
	"strings"
	"testing"
)

const hostTeste = "atalho.test"

func TestValidarURLAceita(t *testing.T) {
	casos := []struct{ entrada, saida string }{
		{"https://www.fiap.com.br", "https://www.fiap.com.br"},
		{"  http://exemplo.com/caminho?q=1#topo  ", "http://exemplo.com/caminho?q=1#topo"},
		{"HTTPS://Exemplo.com", "https://Exemplo.com"},
		{"https://exemplo.com:8443/x", "https://exemplo.com:8443/x"},
		{"https://8.8.8.8/dns", "https://8.8.8.8/dns"},
		{"https://[2001:4860:4860::8888]/", "https://[2001:4860:4860::8888]/"},
	}
	for _, c := range casos {
		saida, err := ValidarURL(c.entrada, hostTeste)
		if err != nil {
			t.Errorf("ValidarURL(%q) recusou: %v", c.entrada, err)
			continue
		}
		if saida != c.saida {
			t.Errorf("ValidarURL(%q) = %q, esperado %q", c.entrada, saida, c.saida)
		}
	}
}

func TestValidarURLRecusa(t *testing.T) {
	casos := []string{
		"", "   ", "exemplo.com", "https://", "http:exemplo.com",
		"javascript:alert(1)", "data:text/html,oi", "file:///etc/passwd", "ftp://exemplo.com",
		"https://google.com@site-falso.com", "https://usuario:senha@exemplo.com",
		"http://localhost:3000", "http://LOCALHOST.", "http://app.localhost",
		"http://127.0.0.1", "http://10.0.0.5", "http://192.168.0.1/admin", "http://0.0.0.0",
		"http://169.254.169.254/", "http://[::1]/", "http://[::ffff:127.0.0.1]/",
		"http://2130706433", "http://0x7f.1", "http://127.1",
		"https://atalho.test/aB3xK9p", "https://ATALHO.test./x",
		"https://exemplo.com/" + strings.Repeat("a", MaxTamanhoURL),
	}
	for _, entrada := range casos {
		if saida, err := ValidarURL(entrada, hostTeste); err == nil {
			t.Errorf("ValidarURL(%q) aceitou e devolveu %q", entrada, saida)
		}
	}
}

// O fuzzing gera entradas aleatórias a partir destas sementes e confere que nada aceito é perigoso.
// Rodar só ele: go test -run '^$' -fuzz FuzzValidarURL -fuzztime 30s ./internal/links
func FuzzValidarURL(f *testing.F) {
	for _, s := range []string{"https://www.fiap.com.br/a?b=c", "http://127.0.0.1", "https://a@b.com",
		"javascript:alert(1)", "http://0x7f.1", "http://[::ffff:10.0.0.1]/", "https://atalho.test/x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, entrada string) {
		saida, err := ValidarURL(entrada, hostTeste)
		if err != nil {
			return
		}
		u, err := url.Parse(saida)
		if err != nil {
			t.Fatalf("aceitou %q, mas a saída %q não é URL válida: %v", entrada, saida, err)
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Hostname() == "" {
			t.Fatalf("aceitou %q e devolveu %q, que tem esquema, usuário ou domínio proibido", entrada, saida)
		}
		// O que vai para o banco precisa passar de novo pelas mesmas regras.
		if _, err := ValidarURL(saida, hostTeste); err != nil {
			t.Fatalf("aceitou %q, mas a saída %q seria recusada: %v", entrada, saida, err)
		}
	})
}
