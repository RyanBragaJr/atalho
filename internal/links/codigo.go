package links

import (
	"crypto/rand"
	"math/big"
	"strings"
)

// TamanhoCodigo foi decidido no plano: 7 caracteres.
const TamanhoCodigo = 7

// 58 caracteres, sem 0, O, I e l, que se confundem quando alguém digita o link visto
// num slide ou num papel. Dá 58^7 ≈ 2,2 trilhões de códigos possíveis.
const alfabeto = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// Quantas vezes sortear outro código quando o sorteado já existe no banco.
// Com 1 milhão de links salvos, falhar 3 vezes seguidas é praticamente impossível.
const MaxTentativas = 3

// gerarCodigo sorteia TamanhoCodigo caracteres do alfabeto.
func gerarCodigo() (string, error) {
	codigo := make([]byte, TamanhoCodigo)
	limite := big.NewInt(int64(len(alfabeto)))
	for i := range codigo {
		// crypto/rand: imprevisível. rand.Int sorteia de 0 a limite-1 sem viés de módulo.
		n, err := rand.Int(rand.Reader, limite)
		if err != nil {
			return "", err
		}
		codigo[i] = alfabeto[n.Int64()]
	}
	return string(codigo), nil
}

// codigoValido diz se um texto pode ser um código nosso, sem consultar o banco.
func codigoValido(s string) bool {
	if len(s) != TamanhoCodigo {
		return false
	}
	for i := range len(s) {
		if strings.IndexByte(alfabeto, s[i]) < 0 {
			return false
		}
	}
	return true
}
