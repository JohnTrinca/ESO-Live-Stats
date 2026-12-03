// Comando esometer: legge Encounter.log di ESO e mostra DPS e statistiche
// del gruppo in una pagina web locale.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/JohnTrinca/ESO-Live-Stats/web"
)

// version viene impostata in fase di build: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	var (
		port        = flag.Int("port", 7777, "porta HTTP")
		bind        = flag.String("bind", "127.0.0.1", "indirizzo di ascolto (0.0.0.0 per l'accesso in LAN)")
		logPath     = flag.String("log", "", "percorso di Encounter.log (vuoto = rilevamento automatico)")
		replay      = flag.String("replay", "", "rigioca un file di log invece di seguire quello live")
		open        = flag.Bool("open", false, "apre la finestra app di Edge all'avvio")
		showVersion = flag.Bool("version", false, "stampa la versione ed esce")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("esometer", version)
		return
	}

	// TODO(M2/M3): config.json, tailer, parser, aggregatori, --replay, --open.
	_, _, _ = logPath, replay, open

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.FS))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": version})
	})

	addr := net.JoinHostPort(*bind, strconv.Itoa(*port))
	log.Printf("esometer %s in ascolto su http://%s", version, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
