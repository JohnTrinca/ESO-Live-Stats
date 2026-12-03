// Package web contiene il frontend statico, incluso nell'eseguibile con go:embed.
package web

import "embed"

// FS contiene index.html, app.js, style.css, widgets/ e vendor/.
//
// "all:" serve finché widgets/ e vendor/ contengono solo .gitkeep
// (altrimenti go:embed fallisce su cartelle senza file embeddabili).
//
//go:embed index.html app.js style.css all:widgets all:vendor
var FS embed.FS
