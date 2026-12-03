package fights

import (
	"sort"
	"strings"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// Dettaglio abilità (danno fatto per abilità di ogni giocatore) e danno
// subito dal gruppo (per giocatore e per abilità nemica).

// Quante abilità nemiche mostrare al massimo nel danno subito.
const maxTakenAbilities = 30

// AbsorbedLabel raggruppa il danno subito assorbito dagli scudi: il log non
// dice da quale attacco nemico venga.
const AbsorbedLabel = "Assorbito dagli scudi"

type abilityStat struct {
	damage int64
	hits   int
	crits  int
}

func (a *abilityStat) add(hit int64, result string) {
	a.damage += hit
	a.hits++
	if strings.Contains(result, "CRITICAL") {
		a.crits++
	}
}

func (p *PlayerStats) ability(name string) *abilityStat {
	if p.abilities == nil {
		p.abilities = map[string]*abilityStat{}
	}
	a := p.abilities[name]
	if a == nil {
		a = &abilityStat{}
		p.abilities[name] = a
	}
	return a
}

// AbilitySummary è il danno di un'abilità di un giocatore.
type AbilitySummary struct {
	Name     string  `json:"name"`
	Damage   int64   `json:"damage"`
	DPS      float64 `json:"dps"`
	Share    float64 `json:"share"` // sul danno del giocatore
	Hits     int     `json:"hits"`
	CritRate float64 `json:"critRate"`
}

// abilitySummaries restituisce le abilità per danno decrescente.
func (p *PlayerStats) abilitySummaries(durationMs int64) []AbilitySummary {
	out := make([]AbilitySummary, 0, len(p.abilities))
	for name, a := range p.abilities {
		s := AbilitySummary{Name: name, Damage: a.damage, Hits: a.hits}
		if durationMs > 0 {
			s.DPS = float64(a.damage) * 1000 / float64(durationMs)
		}
		if p.Damage > 0 {
			s.Share = float64(a.damage) / float64(p.Damage)
		}
		if a.hits > 0 {
			s.CritRate = float64(a.crits) / float64(a.hits)
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Damage != out[j].Damage {
			return out[i].Damage > out[j].Damage
		}
		return out[i].Name < out[j].Name
	})
	return out
}

type takenKey struct{ ability, source string }

type takenStat struct {
	amount  int64
	hits    int
	players map[string]bool // chi l'ha subita
}

// TakenSummary è il danno subito dal gruppo per un'abilità nemica.
type TakenSummary struct {
	Ability string  `json:"ability"`
	Source  string  `json:"source"`
	Amount  int64   `json:"amount"`
	Hits    int     `json:"hits"`
	Players int     `json:"players"` // quanti membri l'hanno subita
	Share   float64 `json:"share"`   // sul danno subito dal gruppo
}

// taken registra il danno inflitto da un nemico a un membro del gruppo.
func (t *Tracker) taken(e *parser.CombatEvent, src, tgt *state.Unit) {
	f := t.cur
	if f == nil {
		return
	}
	hit := int64(e.Hit + e.Overflow) // l'overkill del colpo finale conta, come in ESO Logs
	p := f.player(tgt)
	p.Taken += hit
	f.Taken += hit
	ability := t.st.AbilityName(e.AbilityID)
	if e.Result == "DAMAGE_SHIELDED" {
		ability = AbsorbedLabel // l'abilityId è quello dello scudo, non dell'attacco
	}
	k := takenKey{ability: ability, source: src.Name}
	s := f.taken[k]
	if s == nil {
		s = &takenStat{players: map[string]bool{}}
		f.taken[k] = s
	}
	s.amount += hit
	s.hits++
	s.players[p.Key] = true
}

// takenSummaries restituisce le abilità nemiche per danno decrescente.
func (f *Fight) takenSummaries() []TakenSummary {
	out := make([]TakenSummary, 0, len(f.taken))
	for k, s := range f.taken {
		ts := TakenSummary{Ability: k.ability, Source: k.source, Amount: s.amount, Hits: s.hits, Players: len(s.players)}
		if f.Taken > 0 {
			ts.Share = float64(s.amount) / float64(f.Taken)
		}
		out = append(out, ts)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Amount != out[j].Amount {
			return out[i].Amount > out[j].Amount
		}
		return out[i].Ability < out[j].Ability
	})
	if len(out) > maxTakenAbilities {
		out = out[:maxTakenAbilities]
	}
	return out
}
