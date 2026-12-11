package links

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// fuso das estatísticas: o "dia" dos gráficos e a troca diária do sal seguem o horário de Brasília.
var fuso = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err) // a imagem distroless e o Go já trazem os fusos; sem eles, melhor parar logo ao ligar
	}
	return l
}()

// CliqueAnonimo é o que vai para o banco: nada nele identifica quem clicou.
type CliqueAnonimo struct {
	LinkID      int64
	Em          time.Time
	Pais        string
	Estado      string
	Dispositivo string
	Navegador   string
	Origem      string
	Bot         bool
	Visitante   int64
}

// Anonimizador troca o IP e o User-Agent de cada clique por informações que não identificam ninguém.
// Só a goroutine da fila o usa, por isso não precisa de trava.
type Anonimizador struct {
	geo      *Geo
	sal      [16]byte
	diaDoSal time.Time
}

// NovoAnonimizador aceita geo nil: aí os cliques ficam sem país e estado.
func NovoAnonimizador(geo *Geo) *Anonimizador { return &Anonimizador{geo: geo} }

func (a *Anonimizador) Anonimizar(lote []Clique) []CliqueAnonimo {
	anonimos := make([]CliqueAnonimo, len(lote))
	for i, c := range lote {
		pais, estado := a.geo.Localizar(c.IP)
		anonimos[i] = CliqueAnonimo{
			LinkID:      c.LinkID,
			Em:          c.Em,
			Pais:        pais,
			Estado:      estado,
			Dispositivo: classificarDispositivo(c.UserAgent),
			Navegador:   navegador(c.UserAgent),
			Origem:      dominioDeOrigem(c.Origem),
			Bot:         ehBot(c.UserAgent),
			Visitante:   a.visitante(c),
		}
	}
	return anonimos
}

// visitante resume IP + User-Agent + link num número que só se repete no mesmo dia.
// O sal é sorteado a cada dia e nunca é gravado: sem ele, nem quem tiver o banco consegue
// testar os 4 bilhões de IPv4 até achar o de quem clicou.
// shortcut: reiniciar o atalho sorteia outro sal, e quem voltar no mesmo dia conta de novo; guardar o sal do dia se isso pesar.
func (a *Anonimizador) visitante(c Clique) int64 {
	ano, mes, dia := c.Em.In(fuso).Date()
	if hoje := time.Date(ano, mes, dia, 0, 0, 0, 0, fuso); hoje.After(a.diaDoSal) {
		rand.Read(a.sal[:]) // desde o Go 1.24 não devolve erro: se falhar, o programa para
		a.diaDoSal = hoje
	}
	ip := c.IP.As16() // tamanho fixo: o IP não se mistura com o começo do User-Agent
	h := sha256.New()
	h.Write(a.sal[:])
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(c.LinkID)))
	h.Write(ip[:])
	h.Write([]byte(c.UserAgent))
	return int64(binary.BigEndian.Uint64(h.Sum(nil))) // 8 dos 32 bytes bastam para contar visitantes
}

// dominioDeOrigem guarda só de onde a pessoa veio (www.instagram.com), sem o caminho,
// que pode ter dados dela (ex.: ?email=...).
func dominioDeOrigem(referer string) string {
	u, err := url.Parse(referer)
	if err != nil {
		return ""
	}
	dominio := u.Hostname()
	// Byte inválido vira lixo no banco: antes do ToLower, que o trocaria por "�" sem avisar.
	// 253 é o maior domínio possível.
	if !utf8.ValidString(dominio) || len(dominio) > 253 {
		return ""
	}
	return strings.ToLower(dominio)
}
