// Comando esometer: legge Encounter.log di ESO e mostra DPS e statistiche
// del gruppo in una pagina web locale.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/fights"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/meter"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/server"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/tailer"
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
		speed       = flag.Float64("speed", 1, "con -replay: velocità (1 = tempo reale, 0 = massima)")
		replayFrom  = flag.Duration("from", 0, "con -replay: salta veloce fino a questo tempo di log (es. 6m40s)")
		report      = flag.Bool("report", false, "con -replay: stampa il riepilogo dei fight ed esce")
		minDuration = flag.Duration("min-duration", 0, "con -report: ignora i fight più brevi (es. 30s)")
		grace       = flag.Duration("grace", 3*time.Second, "attesa dopo la fine del combattimento prima di chiudere il fight")
		open        = flag.Bool("open", false, "apre la finestra app di Edge all'avvio")
		showVersion = flag.Bool("version", false, "stampa la versione ed esce")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("esometer", version)
		return
	}

	cfg := fights.DefaultConfig()
	cfg.GraceMs = grace.Milliseconds()

	if *report {
		if *replay == "" {
			fail("-report richiede -replay <file>")
		}
		if err := runReport(*replay, cfg, minDuration.Milliseconds(), os.Stdout); err != nil {
			fail(err.Error())
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	m := meter.New(cfg, nil)
	var source func() tailer.Status
	if *replay != "" {
		log.Printf("replay di %s (velocità %gx, da %d ms)", *replay, *speed, replayFrom.Milliseconds())
		source = startReplay(ctx, *replay, *speed, replayFrom.Milliseconds(), m)
	} else {
		path := *logPath
		if path == "" {
			path = tailer.DetectPath()
		}
		log.Printf("seguo %s", path)
		source = startLive(ctx, path, m)
	}

	srv := &server.Server{
		Meter: m, Source: source, Static: web.FS, Version: version, Replay: *replay != "",
		LayoutsPath: filepath.Join(dataDir(), "layouts.json"),
	}
	addr := net.JoinHostPort(*bind, strconv.Itoa(*port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fail(err.Error())
	}
	url := "http://" + addr
	if *bind == "0.0.0.0" || *bind == "" {
		url = "http://localhost:" + strconv.Itoa(*port)
	}
	log.Printf("esometer %s: apri %s", version, url)
	if *open {
		openAppWindow(url)
	}

	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = hs.Shutdown(sh)
	}()
	if err := hs.Serve(ln); err != nil && err != http.ErrServerClosed {
		fail(err.Error())
	}
}

func fail(msg string) {
	log.SetFlags(0)
	log.Print("esometer: ", msg)
	os.Exit(1)
}
