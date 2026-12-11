package links

import "strings"

// Estas funções leem o User-Agent, o texto em que o navegador diz quem é.
// Qualquer um pode mentir nele, então os números são uma estimativa.

// classificarDispositivo separa os cliques em 4 grupos (escolha do Ryan): celular, tablet, computador e outro.
func classificarDispositivo(ua string) string {
	switch {
	case strings.Contains(ua, "iPad"):
		return "tablet"
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "Android") && strings.Contains(ua, "Mobile"):
		return "celular"
	case strings.Contains(ua, "Android"): // o Android só escreve "Mobile" no celular
		return "tablet"
	case strings.Contains(ua, "Windows NT"), strings.Contains(ua, "Macintosh"),
		strings.Contains(ua, "CrOS"), strings.Contains(ua, "X11"):
		return "computador" // o iPad novo também diz "Macintosh", e não há como separar os dois
	}
	return "outro" // TV, videogame, robô ou texto vazio
}

// navegador devolve a família do navegador. A ordem importa: o Edge também escreve "Chrome" e "Safari",
// e o Chrome escreve "Safari", então os mais específicos vêm antes.
func navegador(ua string) string {
	for _, n := range []struct{ marca, nome string }{
		{"Instagram", "Instagram"}, // navegador de dentro do app, onde muito link é aberto
		{"FBAV", "Facebook"},
		{"Edg", "Edge"},
		{"OPR/", "Opera"},
		{"SamsungBrowser", "Samsung Internet"},
		{"Firefox/", "Firefox"},
		{"FxiOS", "Firefox"},
		{"Chrome/", "Chrome"},
		{"CriOS", "Chrome"},
		{"Safari/", "Safari"},
	} {
		if strings.Contains(ua, n.marca) {
			return n.nome
		}
	}
	return "outro"
}

// marcasDeBot inclui os robôs que montam a prévia do link no WhatsApp, Telegram, LinkedIn e afins:
// eles visitam o link antes de qualquer pessoa clicar.
var marcasDeBot = []string{
	"bot", "crawl", "spider", "slurp", "preview", "facebookexternalhit", "whatsapp", "headless",
	"curl/", "wget/", "python", "go-http-client", "java/", "okhttp", "axios", "node-fetch",
}

// ehBot reconhece os robôs que se identificam. Robô que finge ser navegador passa como gente.
func ehBot(ua string) bool {
	ua = strings.ReplaceAll(strings.ToLower(ua), "cubot", "") // CUBOT é marca de celular, não robô
	if ua == "" {
		return true // navegador de verdade sempre manda User-Agent
	}
	for _, marca := range marcasDeBot {
		if strings.Contains(ua, marca) {
			return true
		}
	}
	return false
}
