package tailer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDetect(t *testing.T) {
	dir := t.TempDir()
	mk := func(parts ...string) string { return filepath.Join(append([]string{dir}, parts...)...) }
	live := mk("A", "live", "Logs", "Encounter.log")
	pts := mk("A", "pts", "Logs", "Encounter.log")
	other := mk("B", "live", "Logs", "Encounter.log")
	cands := []string{live, other, pts}

	// nessun file e nessuna cartella: il primo candidato
	if got := detect(cands); got != live {
		t.Errorf("vuoto: %s", got)
	}
	// solo la cartella Logs di B: quella
	os.MkdirAll(filepath.Dir(other), 0o755)
	if got := detect(cands); got != other {
		t.Errorf("cartella: %s", got)
	}
	// due file: il più recente
	for _, p := range []string{live, pts} {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(live, old, old)
	if got := detect(cands); got != pts {
		t.Errorf("più recente: %s", got)
	}
}

func TestCandidatePathsIncludeDocuments(t *testing.T) {
	c := CandidatePaths()
	if len(c) == 0 {
		t.Fatal("nessun candidato")
	}
	if d := documentsDir(); d != "" && c[0] != filepath.Join(d, "Elder Scrolls Online", "live", "Logs", "Encounter.log") {
		t.Errorf("il primo candidato non è nella cartella Documenti reale (%s): %s", d, c[0])
	}
}
