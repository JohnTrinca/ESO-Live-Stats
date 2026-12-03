package fights

import (
	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// Durata del death recap e finestra in cui due eventi di morte dello
// stesso giocatore sono la stessa morte (DIED e DIED_XP).
const (
	recapWindowMs  = 5000
	recapKeepMs    = 8000
	recapMaxEvents = 300
	deathDedupeMs  = 1000
	deathTrailMs   = 100 // eventi scritti subito dopo DIED che fanno parte della morte
)

// RecapEvent è un evento in entrata (danno, cura, scudo) per il recap.
type RecapEvent struct {
	OffsetMs  int64  `json:"offsetMs"` // rispetto alla morte (negativo = prima)
	Kind      string `json:"kind"`     // damage, heal, shield
	Result    string `json:"result"`
	Ability   string `json:"ability"`
	Source    string `json:"source"`
	Amount    int    `json:"amount"`
	Overflow  int    `json:"overflow"` // overkill o overheal
	Health    int    `json:"health"`   // vita dopo l'evento
	MaxHealth int    `json:"maxHealth"`

	t int64
}

// Death è la morte di un membro del gruppo.
type Death struct {
	N         int          `json:"n"`
	OffsetMs  int64        `json:"offsetMs"` // dall'inizio del fight
	Name      string       `json:"name"`
	Account   string       `json:"account"`
	IsLocal   bool         `json:"isLocal"`
	Ability   string       `json:"ability"` // colpo finale
	Killer    string       `json:"killer"`
	Recap     []RecapEvent `json:"recap,omitempty"`
	t         int64
	playerKey string
}

// recapBuffer tiene gli ultimi eventi in entrata per ogni giocatore.
type recapBuffer struct {
	events map[string][]RecapEvent // per chiave del giocatore
}

func newRecapBuffer() *recapBuffer { return &recapBuffer{events: map[string][]RecapEvent{}} }

func (b *recapBuffer) reset() { clear(b.events) }

func (b *recapBuffer) add(key string, ev RecapEvent) {
	list := append(b.events[key], ev)
	// scarta gli eventi troppo vecchi o in eccesso
	i := 0
	for i < len(list) && (list[i].t < ev.t-recapKeepMs || len(list)-i > recapMaxEvents) {
		i++
	}
	if i > 0 {
		list = append([]RecapEvent(nil), list[i:]...)
	}
	b.events[key] = list
}

// before restituisce gli eventi negli ultimi recapWindowMs prima di t.
func (b *recapBuffer) before(key string, t int64) []RecapEvent {
	var out []RecapEvent
	for _, ev := range b.events[key] {
		if ev.t >= t-recapWindowMs && ev.t <= t {
			ev.OffsetMs = ev.t - t
			out = append(out, ev)
		}
	}
	return out
}

func playerKey(u *state.Unit) string {
	if u.CharacterID != 0 {
		return "c" + itoa(u.CharacterID)
	}
	return "u" + itoa(uint64(u.ID))
}

func itoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

func unitName(u *state.Unit) string {
	if u == nil {
		return ""
	}
	return u.Name
}

// incoming registra un evento in entrata su un membro del gruppo.
func (t *Tracker) incoming(e *parser.CombatEvent, kind string) {
	tgt := t.st.Unit(e.Target.UnitID)
	if tgt == nil || !tgt.InGroup() {
		return
	}
	src := t.st.Owner(e.Source.UnitID)
	name := unitName(t.st.Unit(e.Source.UnitID))
	if src != nil && src.ID != e.Source.UnitID && src.Name != "" {
		name = name + " (" + src.Name + ")"
	}
	key := playerKey(tgt)
	ev := RecapEvent{
		Kind: kind, Result: e.Result, Ability: t.st.AbilityName(e.AbilityID), Source: name,
		Amount: e.Hit, Overflow: e.Overflow, Health: e.Target.Health, MaxHealth: e.Target.MaxHealth,
		t: e.Time(),
	}
	t.recap.add(key, ev)

	// il colpo finale è scritto nel log subito DOPO l'evento DIED, con lo
	// stesso tempo: lo si aggiunge al recap della morte appena registrata
	if f := t.cur; f != nil {
		for i := len(f.deaths) - 1; i >= 0; i-- {
			d := f.deaths[i]
			if d.playerKey == key && ev.t >= d.t && ev.t-d.t <= deathTrailMs {
				ev.OffsetMs = ev.t - d.t
				d.Recap = append(d.Recap, ev)
				break
			}
		}
	}
}

// died registra la morte di un membro del gruppo nel fight attivo.
func (t *Tracker) died(e *parser.CombatEvent) {
	f := t.cur
	tgt := t.st.Unit(e.Target.UnitID)
	if f == nil || tgt == nil || !tgt.InGroup() {
		return
	}
	key := playerKey(tgt)
	now := e.Time()
	for i := len(f.deaths) - 1; i >= 0; i-- {
		if d := f.deaths[i]; d.playerKey == key && now-d.t <= deathDedupeMs {
			return // stessa morte (DIED + DIED_XP)
		}
	}
	d := &Death{
		N:         len(f.deaths) + 1,
		OffsetMs:  max(0, now-f.Start),
		Name:      tgt.Name,
		Account:   tgt.Account,
		IsLocal:   tgt.IsLocal,
		Ability:   t.st.AbilityName(e.AbilityID),
		Killer:    unitName(t.st.Unit(e.Source.UnitID)),
		Recap:     t.recap.before(key, now),
		t:         now,
		playerKey: key,
	}
	f.deaths = append(f.deaths, d)
}

// Death restituisce la morte numero n (da 1), con il recap.
func (f *Fight) Death(n int) (Death, bool) {
	if n < 1 || n > len(f.deaths) {
		return Death{}, false
	}
	return *f.deaths[n-1], true
}
