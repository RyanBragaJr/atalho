// Package links cria links curtos, redireciona e conta os cliques sem identificar quem clicou.
package links

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const (
	maxCorpo     = 4 << 10 // 4 KB: sobra para uma URL de 2048 caracteres dentro do JSON
	maxCabecalho = 512     // do User-Agent e do Referer, guarda-se no máximo isto na fila
)

type Servidor struct {
	repo        Repositorio
	registrar   func(Clique) // não pode demorar: roda dentro do redirecionamento
	urlBase     string       // ex.: http://127.0.0.1:8092
	hostProprio string
}

func NovoServidor(repo Repositorio, registrar func(Clique), urlBase string) (*Servidor, error) {
	u, err := url.Parse(urlBase)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("ATALHO_URL_BASE inválida: " + urlBase)
	}
	return &Servidor{repo: repo, registrar: registrar, urlBase: strings.TrimSuffix(urlBase, "/"), hostProprio: u.Hostname()}, nil
}

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", s.criar)
	mux.HandleFunc("GET /api/links/{codigo}/estatisticas", s.estatisticas)
	mux.HandleFunc("GET /{codigo}", s.redirecionar)
	return mux
}

type linkCriado struct {
	Codigo    string `json:"codigo"`
	LinkCurto string `json:"link_curto"`
	URL       string `json:"url"`
	Token     string `json:"token"` // aparece só aqui: o banco guarda apenas o SHA-256 dele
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

	// O token substitui a conta: quem o tem vê as estatísticas do link. São 128 bits sorteados, então
	// um SHA-256 simples basta para guardá-lo; senha fraca é que precisaria de bcrypt.
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))

	// Se o código sorteado já existir, o banco recusa (UNIQUE) e sorteamos outro.
	for range MaxTentativas {
		codigo, err := gerarCodigo()
		if err != nil {
			slog.Error("gerar código", "erro", err)
			responderErro(w, http.StatusInternalServerError, "erro interno")
			return
		}
		err = s.repo.Criar(r.Context(), codigo, destino, hash[:])
		if errors.Is(err, ErrCodigoExiste) {
			slog.Warn("código sorteado já existia, tentando outro")
			continue
		}
		if err != nil {
			slog.Error("salvar link", "erro", err)
			responderErro(w, http.StatusInternalServerError, "erro interno")
			return
		}
		responderJSON(w, http.StatusCreated, linkCriado{Codigo: codigo, LinkCurto: s.urlBase + "/" + codigo, URL: destino, Token: token})
		return
	}
	slog.Error("todas as tentativas deram código repetido", "tentativas", MaxTentativas)
	responderErro(w, http.StatusInternalServerError, "não foi possível gerar um código livre")
}

func (s *Servidor) redirecionar(w http.ResponseWriter, r *http.Request) {
	link, ok := s.buscar(w, r)
	if !ok {
		return
	}
	// 302, não 301: o navegador guarda o 301 e os próximos cliques não chegariam aqui.
	http.Redirect(w, r, link.Destino, http.StatusFound)
	if r.Method != http.MethodGet { // a rota GET também atende HEAD, que só confere se o link existe
		return
	}
	// shortcut: o IP é o da conexão; atrás de um proxy, ler o X-Forwarded-For, e só o que o proxy confiável escreveu.
	conexao, _ := netip.ParseAddrPort(r.RemoteAddr) // sem IP, o clique conta do mesmo jeito, só sem país
	s.registrar(Clique{
		LinkID:    link.ID,
		Em:        time.Now(),
		IP:        conexao.Addr().Unmap(),
		UserAgent: cortar(r.UserAgent(), maxCabecalho), // 10 mil cliques com cabeçalhos de 1 MB encheriam a memória
		Origem:    cortar(r.Referer(), maxCabecalho),
	})
}

func (s *Servidor) estatisticas(w http.ResponseWriter, r *http.Request) {
	link, ok := s.buscar(w, r)
	if !ok {
		return
	}
	token, comBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := sha256.Sum256([]byte(token))
	// Comparação em tempo constante: o tempo de resposta não revela quantos bytes acertaram.
	// Link sem token (das fases 1 e 2) tem TokenHash vazio e nunca confere.
	if !comBearer || subtle.ConstantTimeCompare(hash[:], link.TokenHash) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		responderErro(w, http.StatusUnauthorized, "envie o token de gestão do link: Authorization: Bearer <token>")
		return
	}
	estatisticas, err := s.repo.Estatisticas(r.Context(), link.ID)
	if err != nil {
		slog.Error("estatísticas", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}
	responderJSON(w, http.StatusOK, estatisticas)
}

// buscar acha o link do {codigo} da rota. Quando não acha, já respondeu e devolve ok = false.
func (s *Servidor) buscar(w http.ResponseWriter, r *http.Request) (link Link, ok bool) {
	codigo := r.PathValue("codigo")
	if !codigoValido(codigo) { // formato errado nem chega ao banco
		http.NotFound(w, r)
		return Link{}, false
	}
	link, err := s.repo.Buscar(r.Context(), codigo)
	if errors.Is(err, ErrNaoEncontrado) {
		http.NotFound(w, r)
		return Link{}, false
	}
	if err != nil {
		slog.Error("buscar link", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return Link{}, false
	}
	return link, true
}

func cortar(texto string, max int) string {
	if len(texto) > max {
		return texto[:max]
	}
	return texto
}

func responderJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store") // as respostas levam token e estatísticas: nada de cópia em cache
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // se o cliente já desconectou, não há a quem avisar
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, map[string]string{"erro": mensagem})
}
