package tailer

import (
	"os"
	"path/filepath"
	"runtime"
)

// CandidatePaths restituisce i percorsi possibili di Encounter.log, dal più
// probabile. Su Windows la cartella Documenti può essere spostata in OneDrive.
func CandidatePaths() []string {
	home, _ := os.UserHomeDir()
	rel := filepath.Join("Elder Scrolls Online", "live", "Logs", "Encounter.log")
	var docs []string
	if runtime.GOOS == "windows" {
		docs = append(docs, filepath.Join(home, "Documents"))
		for _, od := range []string{os.Getenv("OneDrive"), os.Getenv("OneDriveConsumer"), filepath.Join(home, "OneDrive")} {
			if od != "" {
				docs = append(docs, filepath.Join(od, "Documents"), filepath.Join(od, "Documenti"))
			}
		}
	} else {
		docs = append(docs, filepath.Join(home, "Documents"))
	}
	seen := map[string]bool{}
	var out []string
	for _, d := range docs {
		p := filepath.Join(d, rel)
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// DetectPath sceglie il percorso di Encounter.log: il primo file esistente,
// altrimenti il primo percorso la cui cartella Logs esiste, altrimenti il
// percorso predefinito (il tailer aspetterà che venga creato).
func DetectPath() string {
	cands := CandidatePaths()
	for _, p := range cands {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	for _, p := range cands {
		if fi, err := os.Stat(filepath.Dir(p)); err == nil && fi.IsDir() {
			return p
		}
	}
	return cands[0]
}
