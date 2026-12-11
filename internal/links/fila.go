package links

import (
	"context"
	"log/slog"
	"net/netip"
	"sync/atomic"
	"time"
)

const (
	tamanhoFila       = 10_000
	tamanhoLote       = 500         // acima disso, gravar cada clique quase não fica mais barato (BenchmarkSalvarCliques)
	intervaloGravacao = time.Second // também é o máximo de cliques que se perde se o processo morrer de repente
)

// Clique é uma visita como chegou. IP, UserAgent e Origem ficam só na memória, por alguns segundos:
// o Anonimizador os reduz antes de qualquer coisa ir para o banco.
type Clique struct {
	LinkID    int64
	Em        time.Time
	IP        netip.Addr
	UserAgent string
	Origem    string // o cabeçalho Referer
}

// Fila recebe os cliques na hora e grava em lotes, numa goroutine só dela.
type Fila struct {
	canal    chan Clique
	salvar   func(context.Context, []Clique) error
	perdidos atomic.Int64
	fim      chan struct{}
}

func NovaFila(salvar func(context.Context, []Clique) error) *Fila {
	f := &Fila{canal: make(chan Clique, tamanhoFila), salvar: salvar, fim: make(chan struct{})}
	go f.gravar()
	return f
}

// Registrar nunca espera: com a fila cheia, o clique é descartado e contado.
// Perder um número na estatística é melhor do que segurar quem clicou.
func (f *Fila) Registrar(c Clique) {
	select {
	case f.canal <- c:
	default:
		f.perdidos.Add(1)
	}
}

// Fechar grava o que sobrou na fila e só então retorna. Chame depois que o servidor parar.
func (f *Fila) Fechar() {
	close(f.canal)
	<-f.fim
}

// gravar junta os cliques e descarrega quando o lote enche ou quando o relógio bate, o que vier primeiro.
func (f *Fila) gravar() {
	defer close(f.fim)
	relogio := time.NewTicker(intervaloGravacao)
	defer relogio.Stop()
	lote := make([]Clique, 0, tamanhoLote)
	for {
		select {
		case c, aberto := <-f.canal:
			if !aberto { // o canal só se declara fechado depois de entregar tudo o que tinha
				f.descarregar(lote)
				f.avisarPerdidos()
				return
			}
			lote = append(lote, c)
			if len(lote) < tamanhoLote {
				continue
			}
		case <-relogio.C:
			f.avisarPerdidos() // aqui, e não a cada lote, para a fila cheia não encher também o log
		}
		f.descarregar(lote)
		lote = lote[:0]
	}
}

func (f *Fila) avisarPerdidos() {
	if n := f.perdidos.Swap(0); n > 0 {
		slog.Warn("fila cheia, cliques descartados", "cliques", n)
	}
}

// shortcut: um lote que falha é descartado; guardar e tentar de novo se a contagem precisar ser exata.
func (f *Fila) descarregar(lote []Clique) {
	if len(lote) == 0 {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := f.salvar(ctx, lote); err != nil {
		slog.Error("gravar cliques", "erro", err, "cliques", len(lote))
	}
}
