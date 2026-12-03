package server

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// maxLayoutsSize limita il file dei layout (protezione da richieste enormi).
const maxLayoutsSize = 256 << 10

// emptyLayouts è la risposta quando il file non esiste ancora: il
// frontend usa allora i layout predefiniti.
const emptyLayouts = `{"layouts":[]}`

// getLayouts restituisce il file dei layout così com'è. Il contenuto è
// gestito dal frontend; il backend controlla solo che sia un oggetto JSON.
func (s *Server) getLayouts(w http.ResponseWriter, _ *http.Request) {
	s.layoutsMu.Lock()
	data, err := os.ReadFile(s.LayoutsPath)
	s.layoutsMu.Unlock()
	if errors.Is(err, fs.ErrNotExist) || s.LayoutsPath == "" {
		data, err = []byte(emptyLayouts), nil
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

// putLayouts sostituisce il file dei layout (scrittura atomica).
func (s *Server) putLayouts(w http.ResponseWriter, r *http.Request) {
	if s.LayoutsPath == "" {
		http.Error(w, "salvataggio dei layout non configurato", http.StatusNotImplemented)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLayoutsSize))
	if err != nil {
		http.Error(w, "layout troppo grande", http.StatusRequestEntityTooLarge)
		return
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		http.Error(w, "JSON non valido: serve un oggetto", http.StatusBadRequest)
		return
	}
	s.layoutsMu.Lock()
	defer s.layoutsMu.Unlock()
	if err := writeFileAtomic(s.LayoutsPath, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".layouts-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // dopo il rename non esiste più
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
