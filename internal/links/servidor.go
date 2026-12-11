// Package links cria links curtos, redireciona e conta os cliques sem identificar quem clicou.
package links

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	maxCorpo     = 4 << 10 // 4 KB: sobra para uma URL de 2048 caracteres dentro do JSON
	maxCabecalho = 512     // do User-Agent e do Referer, guarda-se no máximo isto na fila
)

// validades são as opções de validade, em dias. 0 quer dizer que o link não expira.
var validades = []int{0, 1, 7, 30}

// csp: a página só carrega o que vem do próprio atalho. O token fica no localStorage,
// e um script de fora seria o jeito mais fácil de roubá-lo.
const csp = "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

type Servidor struct {
	repo        Repositorio
	registrar   func(Clique) // não pode demorar: roda dentro do redirecionamento
	urlBase     string       // ex.: http://127.0.0.1:8092
	hostProprio string
	site        fs.FS  // a interface compilada (web/dist); nil quando não há
	indice      []byte // o index.html do site, lido uma vez só

	// Limites por IP; nil desliga (os benchmarks usam um IP só)
	limiteCriar, limiteRedirecionar, limiteAPI *limitador
}

// NovoServidor aceita site nil, ou sem index.html: aí o atalho roda só com a API.
func NovoServidor(repo Repositorio, registrar func(Clique), urlBase string, site fs.FS) (*Servidor, error) {
	u, err := url.Parse(urlBase)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("ATALHO_URL_BASE inválida: " + urlBase)
	}
	s := &Servidor{
		repo: repo, registrar: registrar, urlBase: strings.TrimSuffix(urlBase, "/"), hostProprio: u.Hostname(),
		limiteCriar: novoLimitador(limiteCriar), limiteRedirecionar: novoLimitador(limiteRedirecionar), limiteAPI: novoLimitador(limiteAPI),
	}
	if site != nil {
		if indice, err := fs.ReadFile(site, "index.html"); err == nil {
			s.site, s.indice = site, indice
		}
	}
	return s, nil
}

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", limitar(s.limiteCriar, s.criar))
	mux.HandleFunc("GET /api/links/{codigo}", limitar(s.limiteAPI, s.info))
	mux.HandleFunc("GET /api/links/{codigo}/estatisticas", limitar(s.limiteAPI, s.estatisticas))
	mux.HandleFunc("POST /api/links/{codigo}/desativar", limitar(s.limiteAPI, s.desativar))
	mux.HandleFunc("GET /{codigo}", limitar(s.limiteRedirecionar, s.redirecionar))

	// As telas são uma página só; quem escolhe o que mostrar é o navegador, pelo endereço.
	for _, rota := range []string{"GET /{$}", "GET /meus-links", "GET /painel/{codigo}"} {
		mux.HandleFunc(rota, func(w http.ResponseWriter, _ *http.Request) { s.pagina(w, http.StatusOK) })
	}
	if s.site != nil {
		arquivos := http.FileServerFS(s.site)
		mux.Handle("GET /favicon.svg", arquivos)
		mux.HandleFunc("GET /assets/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // o nome do arquivo muda a cada build
			arquivos.ServeHTTP(w, r)
		})
	}
	return mux
}

type linkCriado struct {
	Codigo    string     `json:"codigo"`
	LinkCurto string     `json:"link_curto"`
	URL       string     `json:"url"`
	ExpiraEm  *time.Time `json:"expira_em"`
	Token     string     `json:"token"` // aparece só aqui: o banco guarda apenas o SHA-256 dele
}

func (s *Servidor) criar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCorpo)
	var pedido struct {
		URL          string `json:"url"`
		ValidadeDias int    `json:"validade_dias"`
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
	if !slices.Contains(validades, pedido.ValidadeDias) {
		responderErro(w, http.StatusBadRequest, "validade_dias deve ser 0 (nunca expira), 1, 7 ou 30")
		return
	}
	var expiraEm *time.Time
	if pedido.ValidadeDias > 0 {
		fim := time.Now().AddDate(0, 0, pedido.ValidadeDias).UTC().Truncate(time.Second)
		expiraEm = &fim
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
		err = s.repo.Criar(r.Context(), codigo, destino, hash[:], expiraEm)
		if errors.Is(err, ErrCodigoExiste) {
			slog.Warn("código sorteado já existia, tentando outro")
			continue
		}
		if err != nil {
			slog.Error("salvar link", "erro", err)
			responderErro(w, http.StatusInternalServerError, "erro interno")
			return
		}
		responderJSON(w, http.StatusCreated, linkCriado{
			Codigo: codigo, LinkCurto: s.urlBase + "/" + codigo, URL: destino, ExpiraEm: expiraEm, Token: token,
		})
		return
	}
	slog.Error("todas as tentativas deram código repetido", "tentativas", MaxTentativas)
	responderErro(w, http.StatusInternalServerError, "não foi possível gerar um código livre")
}

func (s *Servidor) redirecionar(w http.ResponseWriter, r *http.Request) {
	// /aB3xK9p+ é a prévia: mostra para onde o link leva, sem ir até lá.
	if codigo, previa := strings.CutSuffix(r.PathValue("codigo"), "+"); previa && codigoValido(codigo) {
		s.pagina(w, http.StatusOK)
		return
	}
	link, ok := s.buscar(w, r)
	if !ok {
		return
	}
	if !link.Ativo(time.Now()) { // 410: existiu, mas acabou. A tela explica, e o clique não conta.
		s.pagina(w, http.StatusGone)
		return
	}
	// 302, não 301: o navegador guarda o 301 e os próximos cliques não chegariam aqui.
	http.Redirect(w, r, link.Destino, http.StatusFound)
	if r.Method != http.MethodGet { // a rota GET também atende HEAD, que só confere se o link existe
		return
	}
	s.registrar(Clique{
		LinkID:    link.ID,
		Em:        time.Now(),
		IP:        ipDaConexao(r),                      // sem IP, o clique conta do mesmo jeito, só sem país
		UserAgent: cortar(r.UserAgent(), maxCabecalho), // 10 mil cliques com cabeçalhos de 1 MB encheriam a memória
		Origem:    cortar(r.Referer(), maxCabecalho),
	})
}

type infoLink struct {
	Codigo   string     `json:"codigo"`
	URL      string     `json:"url"` // vazio quando o link não está no ar
	CriadoEm time.Time  `json:"criado_em"`
	ExpiraEm *time.Time `json:"expira_em"`
	Ativo    bool       `json:"ativo"`
}

// info é pública: mostra só o que o próprio redirecionamento já revelaria a quem clicasse.
// Por isso, link desativado ou vencido não mostra o destino: quem desativou pode ter tido motivo.
func (s *Servidor) info(w http.ResponseWriter, r *http.Request) {
	link, ok := s.buscar(w, r)
	if !ok {
		return
	}
	info := infoLink{Codigo: r.PathValue("codigo"), CriadoEm: link.CriadoEm, ExpiraEm: link.ExpiraEm, Ativo: link.Ativo(time.Now())}
	if info.Ativo {
		info.URL = link.Destino
	}
	responderJSON(w, http.StatusOK, info)
}

func (s *Servidor) estatisticas(w http.ResponseWriter, r *http.Request) {
	link, ok := s.autorizar(w, r)
	if !ok {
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

func (s *Servidor) desativar(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.autorizar(w, r); !ok {
		return
	}
	if err := s.repo.Desativar(r.Context(), r.PathValue("codigo")); err != nil {
		slog.Error("desativar link", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.WriteHeader(http.StatusNoContent)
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

// autorizar é o buscar das rotas de gestão: além de achar o link, confere o token dele.
func (s *Servidor) autorizar(w http.ResponseWriter, r *http.Request) (Link, bool) {
	link, ok := s.buscar(w, r)
	if !ok {
		return Link{}, false
	}
	token, comBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := sha256.Sum256([]byte(token))
	// Comparação em tempo constante: o tempo de resposta não revela quantos bytes acertaram.
	// Link sem token (das fases 1 e 2) tem TokenHash vazio e nunca confere.
	if !comBearer || subtle.ConstantTimeCompare(hash[:], link.TokenHash) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		responderErro(w, http.StatusUnauthorized, "envie o token de gestão do link: Authorization: Bearer <token>")
		return Link{}, false
	}
	return link, true
}

// limitar responde 429 a quem passou do limite, dizendo em quantos segundos tentar de novo.
func limitar(l *limitador, proximo http.HandlerFunc) http.HandlerFunc {
	if l == nil {
		return proximo
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if ok, espera := l.permitir(ipDaConexao(r), time.Now()); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(espera.Seconds()))))
			responderErro(w, http.StatusTooManyRequests, "muitos pedidos seguidos: tente de novo em instantes")
			return
		}
		proximo(w, r)
	}
}

// ipDaConexao devolve o IP de quem fez o pedido; IPv4 escrito como IPv6 (::ffff:1.2.3.4) volta a ser IPv4.
// shortcut: é o IP da conexão; atrás de um proxy, ler o X-Forwarded-For, e só o que o proxy confiável escreveu.
func ipDaConexao(r *http.Request) netip.Addr {
	conexao, _ := netip.ParseAddrPort(r.RemoteAddr)
	return conexao.Addr().Unmap()
}

// pagina entrega a interface. Sem ela compilada, responde com um texto simples.
func (s *Servidor) pagina(w http.ResponseWriter, status int) {
	if s.indice == nil {
		if status == http.StatusGone {
			http.Error(w, "Este link expirou ou foi desativado.", status)
			return
		}
		http.Error(w, "a interface não foi compilada: rode npm run build na pasta web", http.StatusNotFound)
		return
	}
	cabecalho := w.Header()
	cabecalho.Set("Content-Type", "text/html; charset=utf-8")
	cabecalho.Set("Cache-Control", "no-cache")
	cabecalho.Set("Content-Security-Policy", csp)
	cabecalho.Set("X-Content-Type-Options", "nosniff")
	cabecalho.Set("Referrer-Policy", "no-referrer") // o endereço do painel tem o código do link
	w.WriteHeader(status)
	_, _ = w.Write(s.indice)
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
