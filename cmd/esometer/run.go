package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/meter"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/tailer"
)

// tickMarginMs: margine oltre il periodo di grazia prima di chiudere un fight
// quando il log è fermo, per tollerare la scrittura a blocchi del gioco.
const tickMarginMs = 10_000

// startLive segue Encounter.log e restituisce la funzione di stato.
func startLive(ctx context.Context, path string, m *meter.Meter) func() tailer.Status {
	t := &tailer.Tailer{
		Path:    path,
		OnLine:  m.HandleLine,
		OnReset: m.Reset,
		OnIdle: func() {
			st := m.Stats()
			if st.LogStartUnixMs > 0 {
				m.Tick(time.Now().UnixMilli() - st.LogStartUnixMs - tickMarginMs)
			}
		},
	}
	go func() { _ = t.Run(ctx) }()
	return t.Status
}

// replayer rigioca un log già scritto rispettando i tempi degli eventi.
type replayer struct {
	mu     sync.Mutex
	status tailer.Status
}

func (r *replayer) Status() tailer.Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

// startReplay legge path e invia le righe al meter. Fino a fromMs (tempo di
// log) le righe vanno alla massima velocità; poi alla velocità speed
// (1 = tempo reale, 0 = massima velocità).
func startReplay(ctx context.Context, path string, speed float64, fromMs int64, m *meter.Meter) func() tailer.Status {
	r := &replayer{status: tailer.Status{Path: path}}
	go func() {
		f, err := os.Open(path)
		if err != nil {
			r.mu.Lock()
			r.status.Error = err.Error()
			r.mu.Unlock()
			return
		}
		defer f.Close()
		r.mu.Lock()
		r.status.Found = true
		r.mu.Unlock()

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
		var wallStart time.Time
		var logStart int64 = -1
		for sc.Scan() {
			line := sc.Text()
			t, ok := lineTime(line)
			if ok && t >= fromMs && speed > 0 {
				if logStart < 0 || t < logStart { // primo evento o nuovo BEGIN_LOG
					logStart, wallStart = t, time.Now()
				}
				due := wallStart.Add(time.Duration(float64(t-logStart)/speed) * time.Millisecond)
				if d := time.Until(due); d > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(d):
					}
				}
			}
			m.HandleLine(line)
			r.mu.Lock()
			r.status.LastData = time.Now()
			r.status.CaughtUp = ok && t >= fromMs
			r.mu.Unlock()
		}
		m.Flush()
		r.mu.Lock()
		r.status.CaughtUp = true
		r.mu.Unlock()
	}()
	return r.Status
}

// lineTime legge il tempo (primo campo) di una riga di log.
func lineTime(line string) (int64, bool) {
	i := strings.IndexByte(line, ',')
	if i <= 0 {
		return 0, false
	}
	t, err := strconv.ParseInt(line[:i], 10, 64)
	return t, err == nil
}

// openAppWindow apre la pagina come finestra app di Edge (solo Windows);
// se non riesce, apre il browser predefinito.
func openAppWindow(url string) {
	if err := exec.Command("cmd", "/c", "start", "", "msedge", "--app="+url, "--window-size=420,600").Start(); err != nil {
		_ = exec.Command("open", url).Start() // macOS
	}
}

// dataDir è la cartella di config.json e layouts.json: quella
// dell'eseguibile, oppure quella corrente con "go run" (eseguibile in una
// cartella temporanea).
func dataDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	dir := filepath.Dir(exe)
	if strings.Contains(dir, "go-build") {
		return "."
	}
	return dir
}
