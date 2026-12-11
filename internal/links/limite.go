package links

import (
	"net/netip"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Pedidos por minuto que cada IP pode fazer. Uma pessoa de verdade não chega perto; um script, sim.
const (
	limiteCriar        = 10  // POST /api/links
	limiteRedirecionar = 120 // GET /{codigo}, que também entrega a prévia e a página do 410
	limiteAPI          = 60  // consulta, estatísticas e desativar
)

// limitador é um balde de fichas por IP: o balde começa cheio, cada pedido gasta uma ficha e elas
// voltam aos poucos. Assim passa uma rajada curta (abrir 5 links de uma vez), mas não um fluxo sem fim.
//
// shortcut: o mapa não tem teto; quem tiver milhões de IPs enche a memória até a faxina seguinte.
// Com um proxy na frente (Cloudflare, nginx), limitar lá.
type limitador struct {
	porMinuto int
	mu        sync.Mutex
	baldes    map[netip.Addr]*rate.Limiter
	faxinaEm  time.Time
}

func novoLimitador(porMinuto int) *limitador {
	return &limitador{porMinuto: porMinuto, baldes: map[netip.Addr]*rate.Limiter{}}
}

// permitir gasta uma ficha do IP. Sem ficha, diz quanto falta para a próxima.
func (l *limitador) permitir(ip netip.Addr, agora time.Time) (ok bool, espera time.Duration) {
	chave := chaveDoIP(ip)
	l.mu.Lock()
	defer l.mu.Unlock()
	if agora.Sub(l.faxinaEm) > time.Minute {
		l.faxina(agora)
	}
	balde := l.baldes[chave]
	if balde == nil {
		balde = rate.NewLimiter(rate.Limit(float64(l.porMinuto)/60), l.porMinuto)
		l.baldes[chave] = balde
	}
	if balde.AllowN(agora, 1) {
		return true, 0
	}
	falta := 1 - balde.TokensAt(agora) // em fichas; cada uma leva 60/porMinuto segundos para voltar
	return false, time.Duration(falta / float64(balde.Limit()) * float64(time.Second))
}

// faxina esquece os IPs com o balde já cheio: um balde novo seria igual, então nada se perde.
func (l *limitador) faxina(agora time.Time) {
	for chave, balde := range l.baldes {
		if balde.TokensAt(agora) >= float64(l.porMinuto) {
			delete(l.baldes, chave)
		}
	}
	l.faxinaEm = agora
}

// chaveDoIP decide o que conta como "o mesmo visitante" para o limite.
func chaveDoIP(ip netip.Addr) netip.Addr {
	if ip.Is4() {
		return ip // IPv4 é escasso: em geral, um por casa ou por celular
	}
	// IPv6: cada casa ou celular recebe um bloco /64 inteiro e pode trocar de endereço dentro dele
	// a cada pedido. Por isso o balde é do bloco: os 64 primeiros bits, com o resto zerado.
	// 56 ou 48 pegariam mais rápido quem tem um bloco maior, mas juntariam clientes diferentes.
	return netip.PrefixFrom(ip, 64).Masked().Addr()
}
