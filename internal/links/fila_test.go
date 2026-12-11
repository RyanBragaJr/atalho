package links

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Estes testes rodam dentro do synctest: o relógio é falso, então "esperar 1 segundo" é instantâneo e exato.

// gravador anota o tamanho de cada lote que a fila manda gravar.
type gravador struct {
	trava sync.Mutex // o teste lê enquanto a goroutine da fila escreve
	lotes []int
	falha error
}

func (g *gravador) salvar(_ context.Context, lote []Clique) error {
	g.trava.Lock()
	defer g.trava.Unlock()
	g.lotes = append(g.lotes, len(lote))
	return g.falha
}

func (g *gravador) gravados() []int {
	g.trava.Lock()
	defer g.trava.Unlock()
	return slices.Clone(g.lotes)
}

func encher(f *Fila, cliques int) {
	for range cliques {
		f.Registrar(Clique{LinkID: 1, Em: time.Now()})
	}
}

func TestFilaGravaQuandoORelogioBate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &gravador{}
		f := NovaFila(g.salvar)
		defer f.Fechar()

		encher(f, 3)
		time.Sleep(intervaloGravacao - time.Nanosecond)
		synctest.Wait()
		if len(g.gravados()) != 0 {
			t.Fatalf("gravou antes da hora: %v", g.gravados())
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if !slices.Equal(g.gravados(), []int{3}) {
			t.Fatalf("lotes %v, esperado um de 3", g.gravados())
		}
		time.Sleep(5 * intervaloGravacao)
		synctest.Wait()
		if len(g.gravados()) != 1 {
			t.Errorf("foi ao banco sem ter clique novo: %v", g.gravados())
		}
	})
}

func TestFilaGravaQuandoOLoteEnche(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &gravador{}
		f := NovaFila(g.salvar)
		defer f.Fechar()

		encher(f, tamanhoLote+1)
		synctest.Wait() // sem avançar o relógio
		if !slices.Equal(g.gravados(), []int{tamanhoLote}) {
			t.Errorf("lotes %v, esperado um de %d", g.gravados(), tamanhoLote)
		}
	})
}

func TestFilaGravaOQueSobrouAoFechar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &gravador{}
		f := NovaFila(g.salvar)
		encher(f, 2*tamanhoLote+7)
		f.Fechar()
		if !slices.Equal(g.gravados(), []int{tamanhoLote, tamanhoLote, 7}) {
			t.Errorf("lotes %v, esperado dois cheios e um de 7", g.gravados())
		}
	})
}

func TestFilaCheiaDescartaSemEsperar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		travado := make(chan struct{})
		f := NovaFila(func(context.Context, []Clique) error { <-travado; return nil })

		encher(f, tamanhoLote) // a goroutine pega este lote e fica presa no banco
		synctest.Wait()
		encher(f, tamanhoFila+5) // se Registrar esperasse, o teste travaria aqui
		if n := f.perdidos.Load(); n != 5 {
			t.Errorf("%d cliques descartados, esperado 5", n)
		}
		close(travado)
		f.Fechar()
	})
}

func TestFilaContinuaDepoisDeUmErro(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &gravador{falha: errors.New("banco fora do ar")}
		f := NovaFila(g.salvar)
		encher(f, 2)
		time.Sleep(intervaloGravacao)
		synctest.Wait()
		g.falha = nil
		encher(f, 4)
		f.Fechar()
		if !slices.Equal(g.gravados(), []int{2, 4}) {
			t.Errorf("lotes %v, esperado [2 4]: o que falhou não volta, e o seguinte é gravado", g.gravados())
		}
	})
}
