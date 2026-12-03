package fights

import (
	"sort"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

// Copertura dei debuff sui nemici.
//
// Un debuff è attivo su un'unità finché almeno un'istanza (abilità +
// sorgente) è attiva: più abilityId con lo stesso nome (es. le varie Minor
// Breach) contano come un unico debuff. La copertura si misura dal momento in
// cui il nemico entra in combattimento con il gruppo fino alla sua morte o
// all'ultimo danno del fight.

// debuffInstance identifica un'istanza di un effetto su un'unità.
type debuffInstance struct {
	ability int
	source  int
}

// debuffStat accumula la copertura di un debuff (per nome) su un nemico.
type debuffStat struct {
	active  map[debuffInstance]bool
	since   int64 // inizio del tratto attivo corrente
	covered int64 // ms coperti nei tratti conclusi
}

// DebuffSummary è la copertura di un debuff sul bersaglio principale.
type DebuffSummary struct {
	Name   string  `json:"name"`
	Uptime float64 `json:"uptime"` // 0–1
	Active bool    `json:"active"` // attivo all'ultimo evento
}

// DebuffsSummary è il frame "Debuff sul boss".
type DebuffsSummary struct {
	Target   string          `json:"target"`
	WindowMs int64           `json:"windowMs"`
	Debuffs  []DebuffSummary `json:"debuffs"`
}

// isEnemyDebuff indica un effetto di tipo DEBUFF lanciato da un giocatore
// (o da un suo pet) su un'unità ostile.
func (t *Tracker) isEnemyDebuff(e *parser.EffectChanged) bool {
	ef := t.st.Effects[e.AbilityID]
	if ef == nil || ef.Type != "DEBUFF" {
		return false
	}
	tgt := t.st.Unit(e.Target.UnitID)
	src := t.st.Owner(e.Source.UnitID)
	return tgt != nil && tgt.IsHostile() && src != nil && src.IsPlayer()
}

// debuffEffect aggiorna i debuff attivi sulle unità ostili.
func (t *Tracker) debuffEffect(e *parser.EffectChanged) {
	if !t.isEnemyDebuff(e) {
		return
	}
	unit := e.Target.UnitID
	inst := debuffInstance{ability: e.AbilityID, source: e.Source.UnitID}
	name := t.st.AbilityName(e.AbilityID)
	now := e.Time()
	on := e.Change != "FADED"

	set := t.debuffs[unit]
	if set == nil {
		set = map[debuffInstance]string{}
		t.debuffs[unit] = set
	}
	if on {
		set[inst] = name
	} else {
		delete(set, inst)
	}
	if t.cur != nil {
		if en := t.cur.enemies[unit]; en != nil {
			en.debuff(name, inst, on, now)
		}
	}
}

// forgetUnit dimentica i debuff di un'unità rimossa o il cui id è riusato.
func (t *Tracker) forgetUnit(id int) {
	delete(t.debuffs, id)
	delete(t.buffs, id)
}

// seedDebuffs copia sul nemico appena registrato i debuff già attivi.
func (t *Tracker) seedDebuffs(en *EnemyStats, now int64) {
	for inst, name := range t.debuffs[en.UnitID] {
		en.debuff(name, inst, true, now)
	}
}

func (en *EnemyStats) debuff(name string, inst debuffInstance, on bool, now int64) {
	if en.debuffs == nil {
		en.debuffs = map[string]*debuffStat{}
	}
	d := en.debuffs[name]
	if d == nil {
		d = &debuffStat{active: map[debuffInstance]bool{}}
		en.debuffs[name] = d
	}
	was := len(d.active) > 0
	if on {
		d.active[inst] = true
		if !was {
			d.since = now
		}
		return
	}
	if !d.active[inst] {
		return
	}
	delete(d.active, inst)
	if was && len(d.active) == 0 {
		d.covered += en.overlap(d.since, now)
	}
}

// engage segna il nemico come in combattimento con il gruppo.
func (en *EnemyStats) engage(now int64) {
	if !en.Engaged {
		en.Engaged = true
		en.EngagedAt = now
	}
}

// windowEnd è la fine della finestra di copertura, dato l'ultimo danno
// del fight.
func (en *EnemyStats) windowEnd(fightEnd int64) int64 {
	if en.Dead && en.DiedAt > 0 {
		return min(en.DiedAt, fightEnd)
	}
	return fightEnd
}

// overlap è la parte di [from, to] dentro la finestra di combattimento.
// Prima dell'ingaggio non conta nulla.
func (en *EnemyStats) overlap(from, to int64) int64 {
	if !en.Engaged {
		return 0
	}
	if en.Dead && en.DiedAt > 0 {
		to = min(to, en.DiedAt)
	}
	return max(0, to-max(from, en.EngagedAt))
}

// mainTarget è il nemico su cui misurare i debuff: il boss ingaggiato con
// più vita massima, altrimenti il nemico ingaggiato con più vita massima.
func (f *Fight) mainTarget() *EnemyStats {
	for _, e := range f.Enemies() { // boss prima, poi per vita massima
		if e.Engaged {
			return e
		}
	}
	return nil
}

// Debuffs calcola la copertura dei debuff sul bersaglio principale.
func (f *Fight) Debuffs() *DebuffsSummary {
	en := f.mainTarget()
	if en == nil {
		return nil
	}
	end := en.windowEnd(f.End)
	window := end - en.EngagedAt
	out := &DebuffsSummary{Target: en.Name, WindowMs: max(0, window), Debuffs: []DebuffSummary{}}
	for name, d := range en.debuffs {
		covered := d.covered
		active := len(d.active) > 0
		if active {
			covered += en.overlap(d.since, end)
		}
		ds := DebuffSummary{Name: name, Active: active && !en.Dead}
		if window > 0 {
			ds.Uptime = min(1, float64(covered)/float64(window))
		}
		if ds.Uptime > 0 || ds.Active {
			out.Debuffs = append(out.Debuffs, ds)
		}
	}
	sort.Slice(out.Debuffs, func(i, j int) bool {
		a, b := out.Debuffs[i], out.Debuffs[j]
		if a.Uptime != b.Uptime {
			return a.Uptime > b.Uptime
		}
		return a.Name < b.Name
	})
	return out
}
