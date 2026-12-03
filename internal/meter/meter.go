// Package meter collega parser, stato e aggregatori: riceve righe di log
// e mantiene i fight aggiornati. È sicuro per l'uso concorrente.
package meter

import (
	"sync"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/fights"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// Meter elabora le righe del log.
type Meter struct {
	mu      sync.Mutex
	st      *state.State
	tr      *fights.Tracker
	lines   int64
	errors  int64
	lastErr error
	lastT   int64 // tempo di log dell'ultimo evento
	version int64 // aumenta a ogni evento che può cambiare i riepiloghi
}

// New crea un Meter. onEnd, se non nil, viene chiamata (con il lock
// tenuto) alla chiusura di ogni fight.
func New(cfg fights.Config, onEnd func(*fights.Fight)) *Meter {
	st := state.New()
	m := &Meter{st: st, tr: fights.NewTracker(st, cfg)}
	m.tr.OnEnd = onEnd
	return m
}

// HandleLine elabora una riga di log. Le righe non valide sono contate e
// ignorate.
func (m *Meter) HandleLine(line string) {
	ev, err := parser.Parse(line)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lines++
	if err != nil {
		m.errors++
		m.lastErr = err
		return
	}
	if ev == nil {
		return
	}
	m.st.Apply(ev)
	m.tr.Handle(ev)
	m.lastT = ev.Time()
	switch ev.(type) {
	case *parser.CombatEvent, *parser.EffectChanged, *parser.BeginCast:
		m.version++
	}
}

// Reset azzera tutto (es. file del log sostituito).
func (m *Meter) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	reset := &parser.BeginLog{}
	m.st.Apply(reset)
	m.tr.Handle(reset) // chiude il fight attivo e azzera lo stato di combattimento
	m.version++
}

// Flush chiude il fight attivo.
func (m *Meter) Flush() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tr.Flush()
	m.version++
}

// Tick chiude il fight attivo se è scaduto al tempo di log now.
func (m *Meter) Tick(now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tr.Current() != nil {
		m.tr.Tick(now)
		if m.tr.Current() == nil {
			m.version++
		}
	}
}

// Stats descrive l'avanzamento della lettura.
type Stats struct {
	Lines          int64
	Errors         int64
	LastError      string
	LastLogTime    int64 // ms dall'inizio del log
	LogStartUnixMs int64
	Zone           string
	Version        int64
}

// Stats restituisce lo stato della lettura.
func (m *Meter) Stats() Stats {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Stats{
		Lines: m.lines, Errors: m.errors, LastLogTime: m.lastT,
		LogStartUnixMs: m.st.LogStartUnixMs, Zone: m.st.Zone, Version: m.version,
	}
	if m.lastErr != nil {
		s.LastError = m.lastErr.Error()
	}
	return s
}

// Current restituisce il riepilogo del fight attivo o dell'ultimo concluso.
func (m *Meter) Current() (fights.Summary, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.tr.Last()
	if f == nil {
		return fights.Summary{}, false
	}
	return f.Summary(), true
}

// History restituisce i riepiloghi dei fight conclusi, dal più recente.
func (m *Meter) History() []fights.Summary {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.tr.History()
	out := make([]fights.Summary, 0, len(h))
	for i := len(h) - 1; i >= 0; i-- {
		out = append(out, h[i].Summary())
	}
	return out
}

// Fight restituisce il riepilogo del fight con l'id dato (attivo o storico).
func (m *Meter) Fight(id int) (fights.Summary, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f := m.tr.Current(); f != nil && f.ID == id {
		return f.Summary(), true
	}
	for _, f := range m.tr.History() {
		if f.ID == id {
			return f.Summary(), true
		}
	}
	return fights.Summary{}, false
}

// Death restituisce la morte n (da 1) del fight id, con il recap.
func (m *Meter) Death(id, n int) (fights.Death, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f := m.tr.Current(); f != nil && f.ID == id {
		return f.Death(n)
	}
	for _, f := range m.tr.History() {
		if f.ID == id {
			return f.Death(n)
		}
	}
	return fights.Death{}, false
}

// Ultimates restituisce l'ultimate attuale dei membri del gruppo.
func (m *Meter) Ultimates() []fights.UltimateSummary {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tr.Ultimates(m.lastT)
}
