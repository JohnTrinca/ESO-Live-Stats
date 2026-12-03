package fights

import (
	"sort"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

// Buff di gruppo: copertura dei buff principali (Major/Minor e simili) su
// ogni membro del gruppo, dall'inizio alla fine del fight. Si seguono solo
// i buff di questo elenco: i giocatori hanno decine di effetti permanenti
// (passivi, set) che non interessano.
var trackedBuffs = map[string]bool{}

func init() {
	for _, n := range []string{
		"Major Courage", "Minor Courage", "Major Force", "Minor Force",
		"Major Slayer", "Minor Slayer", "Major Berserk", "Minor Berserk",
		"Powerful Assault", "Empower", "Aggressive Horn",
		"Major Brutality", "Minor Brutality", "Major Sorcery", "Minor Sorcery",
		"Major Savagery", "Minor Savagery", "Major Prophecy", "Minor Prophecy",
		"Major Heroism", "Minor Heroism",
		"Major Resolve", "Minor Resolve", "Major Protection", "Minor Protection",
		"Major Evasion", "Minor Evasion", "Minor Toughness", "Minor Aegis",
		"Major Fortitude", "Minor Fortitude", "Major Endurance", "Minor Endurance",
		"Major Intellect", "Minor Intellect", "Major Vitality", "Minor Vitality",
		"Major Mending", "Minor Mending", "Major Expedition", "Minor Expedition",
	} {
		trackedBuffs[n] = true
	}
}

// coverage segue i tratti in cui un effetto è attivo (almeno un'istanza).
type coverage struct {
	active    map[debuffInstance]bool
	since     int64
	intervals [][2]int64 // tratti conclusi
}

func (c *coverage) set(inst debuffInstance, on bool, now int64) {
	if c.active == nil {
		c.active = map[debuffInstance]bool{}
	}
	was := len(c.active) > 0
	if on {
		c.active[inst] = true
		if !was {
			c.since = now
		}
		return
	}
	if !c.active[inst] {
		return
	}
	delete(c.active, inst)
	if len(c.active) == 0 && now > c.since {
		c.intervals = append(c.intervals, [2]int64{c.since, now})
	}
}

// within è il tempo coperto dentro [from, to].
func (c *coverage) within(from, to int64) int64 {
	var sum int64
	add := func(a, b int64) { sum += max(0, min(b, to)-max(a, from)) }
	for _, iv := range c.intervals {
		add(iv[0], iv[1])
	}
	if len(c.active) > 0 {
		add(c.since, to)
	}
	return sum
}

// buffEffect aggiorna i buff seguiti sui membri del gruppo.
func (t *Tracker) buffEffect(e *parser.EffectChanged) {
	ef := t.st.Effects[e.AbilityID]
	if ef == nil || ef.Type != "BUFF" {
		return
	}
	name := t.st.AbilityName(e.AbilityID)
	if !trackedBuffs[name] {
		return
	}
	tgt := t.st.Unit(e.Target.UnitID)
	if tgt == nil || !tgt.InGroup() {
		return
	}
	inst := debuffInstance{ability: e.AbilityID, source: e.Source.UnitID}
	on := e.Change != "FADED"
	set := t.buffs[tgt.ID]
	if set == nil {
		set = map[debuffInstance]string{}
		t.buffs[tgt.ID] = set
	}
	if on {
		set[inst] = name
	} else {
		delete(set, inst)
	}
	if t.cur != nil {
		t.cur.buff(playerKey(tgt), name).set(inst, on, e.Time())
	}
}

func (f *Fight) buff(key, name string) *coverage {
	m := f.buffs[key]
	if m == nil {
		m = map[string]*coverage{}
		f.buffs[key] = m
	}
	c := m[name]
	if c == nil {
		c = &coverage{}
		m[name] = c
	}
	return c
}

// seedBuffs copia nel fight appena aperto i buff già attivi sul gruppo.
func (t *Tracker) seedBuffs(f *Fight, now int64) {
	for id, set := range t.buffs {
		u := t.st.Unit(id)
		if u == nil || !u.InGroup() {
			continue
		}
		f.player(u) // il giocatore fa parte del fight anche se non fa danni
		for inst, name := range set {
			f.buff(playerKey(u), name).set(inst, true, now)
		}
	}
}

// BuffPlayer è la copertura di un buff su un giocatore.
type BuffPlayer struct {
	Name    string  `json:"name"`
	IsLocal bool    `json:"isLocal"`
	Uptime  float64 `json:"uptime"`
}

// BuffSummary è la copertura media di un buff sul gruppo.
type BuffSummary struct {
	Name    string       `json:"name"`
	Uptime  float64      `json:"uptime"` // media sui membri del fight
	Players []BuffPlayer `json:"players"`
}

// Buffs calcola la copertura dei buff seguiti sui membri del fight.
func (f *Fight) Buffs() []BuffSummary {
	window := f.End - f.Start
	players := f.Players()
	if window <= 0 || len(players) == 0 {
		return []BuffSummary{}
	}
	names := map[string]bool{}
	for _, m := range f.buffs {
		for n := range m {
			names[n] = true
		}
	}
	out := []BuffSummary{}
	for name := range names {
		bs := BuffSummary{Name: name}
		var sum float64
		for _, p := range players {
			var up float64
			if c := f.buffs[p.Key][name]; c != nil {
				up = min(1, float64(c.within(f.Start, f.End))/float64(window))
			}
			sum += up
			bs.Players = append(bs.Players, BuffPlayer{Name: p.Name, IsLocal: p.IsLocal, Uptime: up})
		}
		bs.Uptime = sum / float64(len(players))
		if bs.Uptime > 0 {
			out = append(out, bs)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Uptime != out[j].Uptime {
			return out[i].Uptime > out[j].Uptime
		}
		return out[i].Name < out[j].Name
	})
	return out
}
