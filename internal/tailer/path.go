package tailer

import (
	"os"
	"path/filepath"
	"runtime"
)

// Cartelle del client sotto "Elder Scrolls Online": live (NA ed EU), più
// le varianti del server di test e quella storica dell'EU.
var clientDirs = []string{"live", "liveeu", "pts"}

// CandidatePaths restituisce i percorsi possibili di Encounter.log, dal più
// probabile. Su Windows la cartella Documenti può essere spostata su un
// altro disco o in OneDrive (personale o aziendale), e il suo nome
// visualizzato può essere tradotto: si chiede a Windows quella reale e si
// provano anche le posizioni più comuni.
func CandidatePaths() []string {
	home, _ := os.UserHomeDir()
	var docs []string
	if d := documentsDir(); d != "" {
		docs = append(docs, d)
	}
	docs = append(docs, filepath.Join(home, "Documents"))
	if runtime.GOOS == "windows" {
		for _, od := range []string{
			os.Getenv("OneDrive"), os.Getenv("OneDriveConsumer"), os.Getenv("OneDriveCommercial"),
			filepath.Join(home, "OneDrive"),
		} {
			if od != "" {
				docs = append(docs, filepath.Join(od, "Documents"), filepath.Join(od, "Documenti"))
			}
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, client := range clientDirs {
		for _, d := range docs {
			p := filepath.Join(d, "Elder Scrolls Online", client, "Logs", "Encounter.log")
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// DetectPath sceglie il percorso di Encounter.log: tra i file esistenti
// quello modificato più di recente, altrimenti il primo percorso la cui
// cartella Logs esiste, altrimenti il percorso predefinito (il tailer
// aspetterà che venga creato).
func DetectPath() string {
	return detect(CandidatePaths())
}

func detect(cands []string) string {
	best := ""
	var bestMod int64
	for _, p := range cands {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			if m := fi.ModTime().UnixNano(); best == "" || m > bestMod {
				best, bestMod = p, m
			}
		}
	}
	if best != "" {
		return best
	}
	for _, p := range cands {
		if fi, err := os.Stat(filepath.Dir(p)); err == nil && fi.IsDir() {
			return p
		}
	}
	return cands[0]
}
