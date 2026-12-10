package links

import (
	"strings"
	"testing"
)

func TestAlfabetoETentativas(t *testing.T) {
	if len(alfabeto) < 32 {
		t.Fatalf("alfabeto com só %d caracteres: poucos códigos possíveis", len(alfabeto))
	}
	vistos := map[rune]bool{}
	for _, c := range alfabeto {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			t.Errorf("%q não é letra nem número: precisa caber na URL sem escape", c)
		}
		if vistos[c] {
			t.Errorf("%q aparece duas vezes: deixaria o sorteio viciado", c)
		}
		vistos[c] = true
	}
	if MaxTentativas < 1 {
		t.Fatal("MaxTentativas precisa ser pelo menos 1")
	}
}

func TestGerarCodigo(t *testing.T) {
	vistos := map[string]bool{}
	for range 1000 {
		c, err := gerarCodigo()
		if err != nil {
			t.Fatal(err)
		}
		if !codigoValido(c) {
			t.Fatalf("o código gerado %q não passa em codigoValido", c)
		}
		if vistos[c] {
			t.Fatalf("o código %q saiu duas vezes em 1000 sorteios", c)
		}
		vistos[c] = true
	}
}

func TestCodigoValido(t *testing.T) {
	primeiro := string(alfabeto[0])
	casos := map[string]bool{
		strings.Repeat(primeiro, TamanhoCodigo): true,
		"":                                      false,
		strings.Repeat(primeiro, TamanhoCodigo-1): false,
		strings.Repeat(primeiro, TamanhoCodigo+1): false,
		"abc-def": false,
		"abc/def": false,
		"api":     false,
		strings.Repeat(primeiro, TamanhoCodigo-1) + "_": false,
	}
	for entrada, esperado := range casos {
		if codigoValido(entrada) != esperado {
			t.Errorf("codigoValido(%q) = %v, esperado %v", entrada, !esperado, esperado)
		}
	}
}
