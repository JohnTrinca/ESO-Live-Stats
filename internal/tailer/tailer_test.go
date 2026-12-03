package tailer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFindLastBeginLog(t *testing.T) {
	old := searchChunk
	searchChunk = 64 // blocchi piccoli per provare i confini
	defer func() { searchChunk = old }()

	filler := strings.Repeat("123,EFFECT_CHANGED,GAINED,1,2,3\r\n", 20)
	tests := []struct {
		name string
		data string
		want int64
	}{
		{"vuoto", "", 0},
		{"nessun BEGIN_LOG", filler, 0},
		{"solo all'inizio", "5,BEGIN_LOG,1,15\r\n" + filler, 0},
		{"ultimo dei due", "5,BEGIN_LOG,1,15\r\n" + filler + "7,BEGIN_LOG,2,15\r\n" + filler, int64(18 + len(filler))},
		{"in fondo", filler + "5,BEGIN_LOG,1,15", int64(len(filler))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findLastBeginLog(strings.NewReader(tt.data), int64(len(tt.data)))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("offset %d, atteso %d", got, tt.want)
			}
		})
	}
	// tutti i possibili tagli del marcatore rispetto ai blocchi
	for pad := range 80 {
		data := strings.Repeat("x", pad) + "\n5,BEGIN_LOG,1\n" + filler
		got, _ := findLastBeginLog(strings.NewReader(data), int64(len(data)))
		if got != int64(pad+1) {
			t.Fatalf("pad %d: offset %d", pad, got)
		}
	}
}

// collector raccoglie le callback del tailer in modo sicuro.
type collector struct {
	mu       sync.Mutex
	lines    []string
	resets   int
	caughtUp int
}

func (c *collector) snapshot() ([]string, int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.lines...), c.resets, c.caughtUp
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timeout: %s", what)
}

func appendFile(t *testing.T, path, data string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(data); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func TestTailerFollow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Encounter.log")
	c := &collector{}
	tl := &Tailer{
		Path: path,
		Poll: 5 * time.Millisecond,
		OnLine: func(l string) {
			c.mu.Lock()
			c.lines = append(c.lines, l)
			c.mu.Unlock()
		},
		OnReset:    func() { c.mu.Lock(); c.resets++; c.mu.Unlock() },
		OnCaughtUp: func() { c.mu.Lock(); c.caughtUp++; c.mu.Unlock() },
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- tl.Run(ctx) }()
	defer func() {
		cancel()
		<-done
	}()

	// 1. il file non esiste ancora
	time.Sleep(20 * time.Millisecond)
	if tl.Status().Found {
		t.Fatal("Found con file inesistente")
	}

	// 2. creato con una sessione vecchia e una nuova: si legge solo la nuova
	appendFile(t, path, "5,BEGIN_LOG,1,15\r\n10,OLD\r\n5,BEGIN_LOG,2,15\r\n10,A\r\n")
	waitFor(t, "lettura iniziale", func() bool { _, _, cu := c.snapshot(); return cu == 1 })
	lines, resets, _ := c.snapshot()
	if strings.Join(lines, "|") != "5,BEGIN_LOG,2,15|10,A" || resets != 1 {
		t.Fatalf("righe iniziali %q, reset %d", lines, resets)
	}

	// 3. riga scritta a metà: arriva solo quando è completa
	appendFile(t, path, "20,B")
	time.Sleep(30 * time.Millisecond)
	if lines, _, _ := c.snapshot(); len(lines) != 2 {
		t.Fatalf("riga incompleta emessa: %q", lines)
	}
	appendFile(t, path, "BB\r\n30,C\n")
	waitFor(t, "righe nuove", func() bool { l, _, _ := c.snapshot(); return len(l) == 4 })
	if lines, _, _ := c.snapshot(); lines[2] != "20,BBB" || lines[3] != "30,C" {
		t.Fatalf("righe: %q", lines)
	}

	// 4. troncato e riscritto: si riparte
	if err := os.WriteFile(path, []byte("5,BEGIN_LOG,3,15\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "reset dopo troncamento", func() bool { _, r, _ := c.snapshot(); return r == 2 })
	waitFor(t, "riga dopo reset", func() bool { l, _, _ := c.snapshot(); return l[len(l)-1] == "5,BEGIN_LOG,3,15" })
	if st := tl.Status(); !st.Found || st.Offset != st.Size {
		t.Errorf("status: %+v", st)
	}
}
