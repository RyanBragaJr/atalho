// Package web guarda a interface já compilada (npm run build), dentro do próprio binário:
// não precisa de nginx nem de outra pasta no servidor.
package web

import (
	"embed"
	"io/fs"
)

// Sem o build, dist só tem o .gitkeep, e o atalho roda só com a API.
//
//go:embed all:dist
var dist embed.FS

func Site() fs.FS {
	site, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" é um nome fixo e válido: só falharia com o código errado
	}
	return site
}
