package links

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
)

const maxNoRanking = 10

// Estatisticas resume os cliques de um link. Os robôs só entram no campo Bots.
type Estatisticas struct {
	Cliques      int64      `json:"cliques"`
	Visitantes   int64      `json:"visitantes"` // soma dos visitantes únicos de cada dia
	Bots         int64      `json:"bots"`
	PorDia       []Dia      `json:"por_dia"`
	PorHora      []Hora     `json:"por_hora"` // só as horas que tiveram clique
	Paises       []Contagem `json:"paises"`
	Estados      []Contagem `json:"estados"`
	Dispositivos []Contagem `json:"dispositivos"`
	Navegadores  []Contagem `json:"navegadores"`
	Origens      []Contagem `json:"origens"`
}

type Dia struct {
	Dia        string `json:"dia"` // 2026-12-11, no horário de Brasília
	Cliques    int64  `json:"cliques"`
	Visitantes int64  `json:"visitantes"`
}

// Hora junta os cliques de todos os dias numa hora do relógio (0 a 23, horário de Brasília).
type Hora struct {
	Hora    int   `json:"hora"`
	Cliques int64 `json:"cliques"`
}

// Contagem é uma linha de um ranking. Nome vazio quer dizer "não deu para saber";
// em Origens, quer dizer que a pessoa digitou ou colou o link.
type Contagem struct {
	Nome    string `json:"nome"`
	Cliques int64  `json:"cliques"`
}

// Estatisticas manda todas as consultas num lote só: uma ida ao banco em vez de oito.
func (r RepositorioPostgres) Estatisticas(ctx context.Context, linkID int64) (Estatisticas, error) {
	var e Estatisticas
	rankings := []struct {
		destino *[]Contagem
		coluna  string
	}{
		{&e.Paises, "pais"},
		{&e.Estados, "CASE WHEN estado = '' THEN '' ELSE estado || ', ' || pais END"},
		{&e.Dispositivos, "dispositivo"},
		{&e.Navegadores, "navegador"},
		{&e.Origens, "origem"},
	}
	lote := &pgx.Batch{}
	lote.Queue(`SELECT to_char(em AT TIME ZONE $2, 'YYYY-MM-DD'), count(*), count(DISTINCT visitante)
		FROM cliques WHERE link_id = $1 AND NOT bot GROUP BY 1 ORDER BY 1`, linkID, fuso.String())
	lote.Queue(`SELECT extract(hour FROM em AT TIME ZONE $2)::int, count(*)
		FROM cliques WHERE link_id = $1 AND NOT bot GROUP BY 1 ORDER BY 1`, linkID, fuso.String())
	lote.Queue(`SELECT count(*) FROM cliques WHERE link_id = $1 AND bot`, linkID)
	for _, rk := range rankings {
		// A coluna vem da lista fixa acima, nunca do pedido: não há como injetar SQL por aqui.
		lote.Queue(`SELECT `+rk.coluna+`, count(*) FROM cliques WHERE link_id = $1 AND NOT bot
			GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT `+strconv.Itoa(maxNoRanking), linkID)
	}

	resultados := r.pool.SendBatch(ctx, lote)
	defer resultados.Close()
	var err error
	if e.PorDia, err = colher[Dia](resultados); err != nil {
		return Estatisticas{}, err
	}
	if e.PorHora, err = colher[Hora](resultados); err != nil {
		return Estatisticas{}, err
	}
	if err := resultados.QueryRow().Scan(&e.Bots); err != nil {
		return Estatisticas{}, err
	}
	for _, rk := range rankings {
		if *rk.destino, err = colher[Contagem](resultados); err != nil {
			return Estatisticas{}, err
		}
	}
	for _, d := range e.PorDia {
		e.Cliques += d.Cliques
		e.Visitantes += d.Visitantes
	}
	return e, resultados.Close()
}

// colher lê o resultado da próxima consulta do lote, uma linha por item, na ordem das colunas.
func colher[T any](resultados pgx.BatchResults) ([]T, error) {
	linhas, err := resultados.Query()
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[T])
}
