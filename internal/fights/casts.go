package fights

import (
	"sort"
	"strings"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// CPM, sinergie e resurrezioni, dai BEGIN_CAST dei membri del gruppo.
//
// BEGIN_CAST è registrato per tutti i membri e comprende anche attacchi
// leggeri e pesanti, cambio arma, bash, schivate, pozioni e sinergie. Le
// sinergie si riconoscono dagli EFFECT_INFO che le concedono.

// Cast che avvengono poco prima del primo danno (il primo colpo arriva dopo
// il cast) e che vanno contati nel fight che si apre.
const preFightCastMs = 3000

// Finestra in cui il cast completato e la conferma con la pietra dell'anima
// sono la stessa resurrezione: chi è morto deve accettarla, anche dopo
// diversi secondi.
const rezDedupeMs = 30_000

type castKind int

const (
	castIgnored castKind = iota
	castLight
	castHeavy
	castSkill
	castSynergy
)

// Azioni che non sono skill della barra.
var ignoredCasts = map[string]bool{
	"Swap Weapons": true, "Bash": true, "Roll Dodge": true, "Break Free": true,
	"Block": true, "Sprint": true, "Crouch": true, "Resurrect": true,
	"Revive (Death Dialog)": true, "Death Achieve Check": true,
}

func (t *Tracker) classifyCast(abilityID int, name string) castKind {
	switch {
	case t.synergies[abilityID]:
		return castSynergy
	case strings.HasPrefix(name, "Light Attack"):
		return castLight
	case strings.HasPrefix(name, "Heavy Attack"):
		return castHeavy
	case name == "" || ignoredCasts[name] || strings.HasPrefix(name, "Restore "):
		return castIgnored // le pozioni si chiamano "Restore Magicka", "Restore Health"…
	}
	return castSkill
}

type pendingCast struct {
	t      int64
	unitID int
	kind   castKind
	name   string
}

// cast registra un BEGIN_CAST di un membro del gruppo.
func (t *Tracker) cast(e *parser.BeginCast) {
	u := t.st.Unit(e.Source.UnitID)
	if u == nil || !u.InGroup() {
		return
	}
	name := t.st.AbilityName(e.AbilityID)
	now := e.Time()
	if name == "Resurrect" {
		if len(t.rezCasts) > 100 { // END_CAST perse: non crescere all'infinito
			clear(t.rezCasts)
		}
		t.rezCasts[e.CastTrackID] = rezCast{caster: u.ID, target: e.Target.UnitID}
		return
	}
	kind := t.classifyCast(e.AbilityID, name)
	if kind == castIgnored {
		return
	}
	pc := pendingCast{t: now, unitID: u.ID, kind: kind, name: name}
	if t.cur == nil {
		// nessun fight: lo si tiene per un fight che si apra a breve
		i := 0
		for i < len(t.preCasts) && t.preCasts[i].t < now-preFightCastMs {
			i++
		}
		t.preCasts = append(t.preCasts[i:], pc)
		return
	}
	t.cur.addCast(t.st, pc)
}

// flushPreCasts conta nel fight appena aperto i cast degli ultimi istanti.
func (t *Tracker) flushPreCasts(f *Fight, now int64) {
	for _, pc := range t.preCasts {
		if pc.t >= now-preFightCastMs {
			f.addCast(t.st, pc)
		}
	}
	t.preCasts = t.preCasts[:0]
}

func (f *Fight) addCast(st *state.State, pc pendingCast) {
	u := st.Unit(pc.unitID)
	if u == nil || !u.InGroup() {
		return
	}
	p := f.player(u)
	switch pc.kind {
	case castLight:
		p.LightAttacks++
	case castHeavy:
		p.HeavyAttacks++
	case castSkill:
		p.Skills++
	case castSynergy:
		if p.synergies == nil {
			p.synergies = map[string]int{}
		}
		p.synergies[pc.name]++
	}
}

// Resurrezioni: il cast "Resurrect" conta solo se completato (END_CAST
// COMPLETED con lo stesso castTrackId); le pietre dell'anima arrivano come
// COMBAT_EVENT SOUL_GEM_RESURRECTION_ACCEPTED.

type rezCast struct{ caster, target int }

// Resurrection è una resurrezione di un membro del gruppo.
type Resurrection struct {
	OffsetMs int64  `json:"offsetMs"` // dall'inizio del fight
	By       string `json:"by"`
	Target   string `json:"target"`
	SoulGem  bool   `json:"soulGem"`
}

func (t *Tracker) endCast(e *parser.EndCast) {
	rc, ok := t.rezCasts[e.CastTrackID]
	if !ok {
		return
	}
	delete(t.rezCasts, e.CastTrackID)
	if e.Result == "COMPLETED" {
		t.resurrected(e.Time(), rc.caster, rc.target, false)
	}
}

func (t *Tracker) resurrected(now int64, casterID, targetID int, soulGem bool) {
	f := t.cur
	if f == nil {
		return
	}
	r := Resurrection{OffsetMs: max(0, now-f.Start), SoulGem: soulGem}
	if u := t.st.Unit(casterID); u != nil {
		r.By = u.Name
	}
	if u := t.st.Unit(targetID); u != nil && u.ID != casterID {
		r.Target = u.Name
	}
	// il cast completato e la conferma con la pietra dell'anima sono la
	// stessa resurrezione (vedi rezDedupeMs)
	for i := len(f.resurrections) - 1; i >= 0; i-- {
		prev := &f.resurrections[i]
		if r.OffsetMs-prev.OffsetMs > rezDedupeMs {
			break
		}
		if prev.Target == r.Target && r.SoulGem && !prev.SoulGem {
			prev.SoulGem = prev.SoulGem || r.SoulGem
			return
		}
	}
	f.resurrections = append(f.resurrections, r)
}

// SynergyCount è l'uso di una sinergia.
type SynergyCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func (p *PlayerStats) synergySummaries() []SynergyCount {
	out := make([]SynergyCount, 0, len(p.synergies))
	for n, c := range p.synergies {
		out = append(out, SynergyCount{Name: n, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}
