// Package links cria links curtos e faz o redirecionamento.
package links

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

const maxCorpo = 4 << 10 // 4 KB: sobra para uma URL de 2048 caracteres dentro do JSON

type Servidor struct {
	repo        Repositorio
	urlBase     string // ex.: http://127.0.0.1:8092
	hostProprio string
}

func NovoServidor(repo Repositorio, urlBase string) (*Servidor, error) {
	u, err := url.Parse(urlBase)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("ATALHO_URL_BASE inválida: " + urlBase)
	}
	return &Servidor{repo: repo, urlBase: strings.TrimSuffix(urlBase, "/"), hostProprio: u.Hostname()}, nil
}

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", s.criar)
	mux.HandleFunc("GET /{codigo}", s.redirecionar)
	return mux
}

type linkCriado struct {
	Codigo    string `json:"codigo"`
	LinkCurto string `json:"link_curto"`
	URL       string `json:"url"`
}

func (s *Servidor) criar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCorpo)
	var pedido struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		var grandeDemais *http.MaxBytesError
		if errors.As(err, &grandeDemais) {
			responderErro(w, http.StatusRequestEntityTooLarge, "pedido grande demais")
			return
		}
		responderErro(w, http.StatusBadRequest, `envie um JSON como {"url": "https://..."}`)
		return
	}
	destino, err := ValidarURL(pedido.URL, s.hostProprio)
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}

	// Se o código sorteado já existir, o banco recusa (UNIQUE) e sorteamos outro.
	for range MaxTentativas {
		codigo, err := gerarCodigo()
		if err != nil {
			slog.Error("gerar código", "erro", err)
			responderErro(w, http.StatusInternalServerError, "erro interno")
			return
		}
		err = s.repo.Criar(r.Context(), codigo, destino)
		if errors.Is(err, ErrCodigoExiste) {
			slog.Warn("código sorteado já existia, tentando outro")
			continue
		}
		if err != nil {
			slog.Error("salvar link", "erro", err)
			responderErro(w, http.StatusInternalServerError, "erro interno")
			return
		}
		responderJSON(w, http.StatusCreated, linkCriado{Codigo: codigo, LinkCurto: s.urlBase + "/" + codigo, URL: destino})
		return
	}
	slog.Error("todas as tentativas deram código repetido", "tentativas", MaxTentativas)
	responderErro(w, http.StatusInternalServerError, "não foi possível gerar um código livre")
}

func (s *Servidor) redirecionar(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	if !codigoValido(codigo) { // formato errado nem chega ao banco
		http.NotFound(w, r)
		return
	}
	destino, err := s.repo.Buscar(r.Context(), codigo)
	if errors.Is(err, ErrNaoEncontrado) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("buscar link", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	// 302, não 301: o navegador guarda o 301 e os próximos cliques não chegariam aqui.
	http.Redirect(w, r, destino, http.StatusFound)
}

func responderJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // se o cliente já desconectou, não há a quem avisar
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, map[string]string{"erro": mensagem})
}
