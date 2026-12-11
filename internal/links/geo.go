package links

import (
	"net/netip"

	"github.com/oschwald/maxminddb-golang/v2"
)

// Geo descobre o país e o estado de um IP num arquivo da DB-IP que fica no próprio servidor:
// o IP de quem clicou nunca é enviado a ninguém. Dados: IP Geolocation by DB-IP (https://db-ip.com), CC BY 4.0.
type Geo struct{ banco *maxminddb.Reader }

func AbrirGeo(caminho string) (*Geo, error) {
	banco, err := maxminddb.Open(caminho)
	if err != nil {
		return nil, err
	}
	return &Geo{banco}, nil
}

// Localizar devolve o código do país (BR) e o nome do estado (São Paulo).
// Um Geo nil, ou um IP de rede interna como o 127.0.0.1, devolve os dois vazios.
func (g *Geo) Localizar(ip netip.Addr) (pais, estado string) {
	if g == nil {
		return "", ""
	}
	r := g.banco.Lookup(ip)
	// Um erro aqui só quer dizer "sem país": a localização é um extra, e o clique conta do mesmo jeito.
	_ = r.DecodePath(&pais, "country", "iso_code")
	_ = r.DecodePath(&estado, "subdivisions", 0, "names", "en") // a DB-IP só traz o estado em inglês
	return pais, estado
}
