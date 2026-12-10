package links

import (
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

const MaxTamanhoURL = 2048

// ValidarURL decide se uma URL pode virar link curto e devolve a versão normalizada.
// hostProprio é o domínio do próprio atalho: encurtar um link dele criaria um laço de redirecionamentos.
// O servidor nunca acessa o destino; estas regras protegem quem clica, não o servidor.
func ValidarURL(bruta, hostProprio string) (string, error) {
	bruta = strings.TrimSpace(bruta)
	if bruta == "" {
		return "", errors.New("informe uma URL")
	}
	u, err := url.Parse(bruta)
	if err != nil {
		return "", errors.New("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" { // barra javascript:, data:, file: e cia.
		return "", errors.New("só links http ou https")
	}
	if u.User != nil { // https://google.com@site-falso.com leva ao site falso
		return "", errors.New("URL com usuário antes do @ não é aceita")
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return "", errors.New("a URL não tem domínio")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return "", errors.New("endereços locais não são aceitos")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap() // ::ffff:127.0.0.1 é o mesmo 127.0.0.1
		if !ip.IsGlobalUnicast() || ip.IsPrivate() {
			return "", errors.New("endereços de rede interna não são aceitos")
		}
	} else if terminaEmNumero(host) {
		return "", errors.New("endereço IP em formato incomum não é aceito")
	}
	if hostProprio != "" && host == strings.ToLower(hostProprio) {
		return "", errors.New("não dá para encurtar um link do próprio atalho")
	}
	saida := u.String() // o tamanho vale para o que vai ao banco, depois dos escapes
	if len(saida) > MaxTamanhoURL {
		return "", errors.New("a URL passa de 2048 caracteres")
	}
	return saida, nil
}

// terminaEmNumero imita a regra dos navegadores: se o último pedaço do domínio é um número
// (decimal ou 0x...), o navegador trata tudo como IPv4. Assim, http://2130706433 e http://0x7f.1
// viram 127.0.0.1, que o netip.ParseAddr não reconhece.
func terminaEmNumero(host string) bool {
	ultimo := host[strings.LastIndexByte(host, '.')+1:]
	if ultimo == "" {
		return false
	}
	if _, err := strconv.ParseUint(ultimo, 10, 64); err == nil {
		return true
	}
	if hexa, ok := strings.CutPrefix(ultimo, "0x"); ok {
		_, err := strconv.ParseUint("0"+hexa, 16, 64)
		return err == nil
	}
	return false
}
