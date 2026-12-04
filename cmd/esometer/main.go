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

	"github.com/JohnTrinca/ESO-Live-Stats/internal/config"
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
		open        = flag.Bool("open", false, "apre la finestra app di Edge all'avvio (predefinito: openOnStart in config.json)")
		showVersion = flag.Bool("version", false, "stampa la versione ed esce")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("esometer", version)
		return
	}

	if *report {
		cfg := fights.DefaultConfig()
		cfg.GraceMs = grace.Milliseconds()
		if *replay == "" {
			fail("-report richiede -replay <file>")
		}
		if err := runReport(*replay, cfg, minDuration.Milliseconds(), os.Stdout); err != nil {
			fail(err.Error())
		}
		return
	}

	// config.json accanto all'eseguibile; i flag indicati esplicitamente
	// hanno la precedenza
	cfgPath := filepath.Join(dataDir(), "config.json")
	conf, created, err := config.Load(cfgPath)
	if err != nil {
		fail(err.Error())
	}
	if created {
		log.Printf("creato %s con le impostazioni predefinite", cfgPath)
	}
	setFlags := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })
	if setFlags["port"] {
		conf.Port = *port
	}
	if setFlags["bind"] {
		conf.Bind = *bind
	}
	if setFlags["log"] {
		conf.LogPath = *logPath
	}
	if setFlags["grace"] {
		conf.CombatGraceMs = grace.Milliseconds()
	}
	openWindow := conf.OpenOnStart && *replay == "" // in replay solo con -open
	if setFlags["open"] {
		openWindow = *open
	}

	cfg := fights.Config{GraceMs: conf.CombatGraceMs, HistorySize: conf.HistorySize}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	m := meter.New(cfg, nil)
	var source func() tailer.Status
	if *replay != "" {
		log.Printf("replay di %s (velocità %gx, da %d ms)", *replay, *speed, replayFrom.Milliseconds())
		source = startReplay(ctx, *replay, *speed, replayFrom.Milliseconds(), m)
	} else {
		path := conf.LogPath
		if path == "" {
			path = tailer.DetectPath()
		}
		log.Printf("seguo %s", path)
		if _, err := os.Stat(path); err != nil {
			logNotFound(path, conf.LogPath != "", cfgPath)
		}
		source = startLive(ctx, path, m)
	}

	srv := &server.Server{
		Meter: m, Source: source, Static: web.FS, Version: version, Replay: *replay != "",
		LayoutsPath:  filepath.Join(dataDir(), "layouts.json"),
		PushInterval: time.Duration(conf.PushIntervalMs) * time.Millisecond,
	}
	addr := net.JoinHostPort(conf.Bind, strconv.Itoa(conf.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fail(fmt.Sprintf("non riesco ad aprire la porta %d (%v). ESO Meter è già avviato? Altrimenti cambia \"port\" in %s", conf.Port, err, cfgPath))
	}
	url := "http://" + addr
	if conf.Bind == "0.0.0.0" || conf.Bind == "::" {
		url = "http://localhost:" + strconv.Itoa(conf.Port)
	}
	log.Printf("ESO Meter %s: apri %s (Ctrl+C per uscire)", version, url)
	if openWindow {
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
	// avviato con doppio clic: la console si chiuderebbe subito
	if len(os.Args) == 1 {
		fmt.Fprint(os.Stderr, "\nPremi Invio per chiudere...")
		fmt.Scanln()
	}
	os.Exit(1)
}

// logNotFound spiega cosa fare quando Encounter.log non c'è ancora: il
// meter resta in attesa e si aggancia appena il file compare.
func logNotFound(path string, fromConfig bool, cfgPath string) {
	log.Printf("Encounter.log non trovato: resto in attesa che compaia.")
	log.Printf("  - in gioco scrivi /encounterlog in chat (va ripetuto a ogni login)")
	if fromConfig {
		log.Printf("  - controlla \"logPath\" in %s", cfgPath)
		return
	}
	log.Printf("  - percorsi provati:")
	for _, p := range tailer.CandidatePaths() {
		log.Printf("      %s", p)
	}
	log.Printf("  - se il log è altrove, scrivi il percorso completo in \"logPath\" in %s", cfgPath)
	log.Printf(`    (es. "logPath": "D:/Documenti/Elder Scrolls Online/live/Logs/Encounter.log", con le barre /) e riavvia`)
}
