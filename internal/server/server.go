package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/fights"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/meter"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/tailer"
)

// Server espone l'API HTTP e i file statici del frontend.
type Server struct {
	Meter        *meter.Meter
	Source       func() tailer.Status // stato della sorgente (tailer o replay)
	Static       fs.FS
	Version      string
	Replay       bool          // la sorgente è un replay: il ritardo non ha senso
	PushInterval time.Duration // predefinito 500 ms
	LayoutsPath  string        // file JSON dei layout della dashboard

	layoutsMu sync.Mutex
}

// Handler restituisce il mux HTTP.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(s.Static))
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/fights/{id}", s.fight)
	mux.HandleFunc("GET /api/fights/{id}/deaths/{n}", s.death)
	mux.HandleFunc("GET /api/stream", s.stream)
	mux.HandleFunc("GET /api/layouts", s.getLayouts)
	mux.HandleFunc("PUT /api/layouts", s.putLayouts)
	return mux
}

// LogInfo descrive la lettura del log per la barra di stato.
type LogInfo struct {
	Path        string `json:"path"`
	Replay      bool   `json:"replay"`
	Found       bool   `json:"found"`
	CaughtUp    bool   `json:"caughtUp"`
	LagMs       int64  `json:"lagMs"`  // ritardo dell'ultimo evento rispetto all'ora attuale
	IdleMs      int64  `json:"idleMs"` // tempo dall'ultima crescita del file
	Zone        string `json:"zone"`
	Lines       int64  `json:"lines"`
	ParseErrors int64  `json:"parseErrors"`
}

// State è il payload di /api/state e dello stream.
type State struct {
	Version string                 `json:"version"`
	Fight   *fights.Summary        `json:"fight"`
	History []fights.Header        `json:"history"`         // dal più recente; il dettaglio con /api/fights/{id}
	Group   []fights.MemberSummary `json:"group,omitempty"` // stato attuale del gruppo, non legato al fight
	Log     LogInfo                `json:"log"`
}

func (s *Server) logInfo() LogInfo {
	st := s.Meter.Stats()
	src := tailer.Status{}
	if s.Source != nil {
		src = s.Source()
	}
	now := time.Now()
	info := LogInfo{
		Path: src.Path, Replay: s.Replay, Found: src.Found, CaughtUp: src.CaughtUp, Zone: st.Zone,
		Lines: st.Lines, ParseErrors: st.Errors,
	}
	if st.LogStartUnixMs > 0 && !s.Replay {
		info.LagMs = max(0, now.UnixMilli()-(st.LogStartUnixMs+st.LastLogTime))
	}
	if !src.LastData.IsZero() {
		info.IdleMs = now.Sub(src.LastData).Milliseconds()
	}
	return info
}

// snapshot costruisce lo stato. topics, se non vuoto, limita i dati a
// quelli richiesti: "damage", "heal", "taken", "abilities", "cpm",
// "synergies", "phases", "enemies",
// "deaths", "debuffs", "buffs" (del fight) e "ultimates", "resources"
// (stato attuale del gruppo).
func (s *Server) snapshot(topics map[string]bool) State {
	out := State{Version: s.Version, History: []fights.Header{}, Log: s.logInfo()}
	for _, h := range s.Meter.History() {
		out.History = append(out.History, h.Header())
	}
	if f, ok := s.Meter.Current(); ok {
		if len(topics) > 0 {
			if !topics["damage"] && !topics["heal"] && !topics["taken"] && !topics["abilities"] &&
				!topics["cpm"] && !topics["synergies"] {
				f.Players = nil
			}
			if !topics["abilities"] {
				for i := range f.Players {
					f.Players[i].Abilities = nil
				}
			}
			if !topics["synergies"] {
				f.Resurrections = nil
				for i := range f.Players {
					f.Players[i].Synergies = nil
				}
			}
			if !topics["taken"] {
				f.TakenBy = nil
			}
			if !topics["phases"] {
				f.Phases = nil
			}
			if !topics["buffs"] {
				f.Buffs = nil
			}
			if !topics["deaths"] {
				f.Deaths = nil
			}
			if !topics["debuffs"] {
				f.Debuffs = nil
			}
			if !topics["enemies"] {
				f.Enemies = nil
			}
		}
		out.Fight = &f
	}
	if len(topics) == 0 || topics["ultimates"] || topics["resources"] {
		out.Group = s.Meter.Group()
	}
	return out
}

func parseTopics(r *http.Request) map[string]bool {
	topics := map[string]bool{}
	for _, t := range strings.Split(r.URL.Query().Get("topics"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			topics[t] = true
		}
	}
	return topics
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "version": s.Version, "log": s.logInfo()})
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.snapshot(parseTopics(r)))
}

func (s *Server) fight(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id non valido", http.StatusBadRequest)
		return
	}
	f, ok := s.Meter.Fight(id)
	if !ok {
		http.Error(w, "fight non trovato", http.StatusNotFound)
		return
	}
	writeJSON(w, f)
}

// stream invia lo stato con Server-Sent Events, al massimo ogni
// PushInterval e solo se è cambiato (più un battito ogni 5 s per la
// barra di stato).
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming non supportato", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	interval := s.PushInterval
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	topics := parseTopics(r)
	lastVersion := int64(-1)
	var lastSent time.Time
	for {
		v := s.Meter.Stats().Version
		if v != lastVersion || time.Since(lastSent) >= 5*time.Second {
			data, err := json.Marshal(s.snapshot(topics))
			if err != nil {
				return
			}
			if _, err := fmt.Fprintf(w, "event: state\ndata: %s\n\n", data); err != nil {
				return
			}
			flusher.Flush()
			lastVersion, lastSent = v, time.Now()
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_ = json.NewEncoder(w).Encode(v)
}

// death restituisce il recap di una morte: gli ultimi secondi di danni,
// cure e scudi ricevuti.
func (s *Server) death(w http.ResponseWriter, r *http.Request) {
	id, err1 := strconv.Atoi(r.PathValue("id"))
	n, err2 := strconv.Atoi(r.PathValue("n"))
	if err1 != nil || err2 != nil {
		http.Error(w, "parametri non validi", http.StatusBadRequest)
		return
	}
	d, ok := s.Meter.Death(id, n)
	if !ok {
		http.Error(w, "morte non trovata", http.StatusNotFound)
		return
	}
	writeJSON(w, d)
}
