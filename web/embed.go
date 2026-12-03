// Package web contiene il frontend statico, incluso nell'eseguibile con go:embed.
package web

import "embed"

// FS contiene la pagina, gli script, i widget e le librerie in vendor/.
//
//go:embed *.html *.js *.css widgets vendor
var FS embed.FS
