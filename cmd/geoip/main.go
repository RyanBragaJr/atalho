// Comando geoip baixa o banco gratuito de geolocalização da DB-IP (licença CC BY 4.0) para dados/.
// Rode na pasta do projeto: go run ./cmd/geoip
package main

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const destino = "dados/dbip-city-lite.mmdb"

func main() {
	if err := baixar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	fmt.Println("pronto:", destino)
}

func baixar() error {
	cliente := &http.Client{Timeout: 10 * time.Minute}
	agora := time.Now().UTC()
	mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
	for range 2 { // no dia 1º o arquivo do mês pode ainda não ter saído; aí vale o do mês anterior
		url := "https://download.db-ip.com/free/dbip-city-lite-" + mes.Format("2006-01") + ".mmdb.gz"
		resposta, err := cliente.Get(url)
		if err != nil {
			return err
		}
		defer resposta.Body.Close()
		if resposta.StatusCode == http.StatusNotFound {
			mes = mes.AddDate(0, -1, 0)
			continue
		}
		if resposta.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", url, resposta.Status)
		}
		fmt.Println("baixando", url)
		return salvar(resposta.Body)
	}
	return errors.New("a DB-IP não tem o arquivo deste mês nem o do anterior")
}

// salvar descompacta num arquivo temporário e só no fim o troca pelo definitivo:
// um download pela metade nunca substitui um arquivo bom.
func salvar(compactado io.Reader) error {
	gz, err := gzip.NewReader(compactado)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(destino), "*.baixando")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // depois do Rename não sobra nada para apagar
	// O gzip confere o checksum no fim: arquivo cortado dá erro aqui.
	if _, err := io.Copy(tmp, gz); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), destino)
}
