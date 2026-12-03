package fights

import (
	"sort"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// Attribuzione degli scudi.
//
// DAMAGE_SHIELDED dice solo chi è stato protetto e quanto è stato assorbito,
// non chi ha lanciato lo scudo. Lo si ricava così:
//   - ogni stato unità contiene il valore attuale dello scudo;
//   - quando un EFFECT_CHANGED (GAINED/UPDATED) fa salire lo scudo del
//     bersaglio, quell'effetto è uno scudo di chi l'ha lanciato, con
//     capacità pari all'aumento;
//   - il danno assorbito consuma per primo lo scudo applicato per ultimo
//     (LIFO); l'eventuale eccedenza va comunque all'ultimo scudo attivo.
//
// È un'approssimazione: sul fight di riferimento gli scudi per giocatore
// sono entro ~10% dalla differenza tra cure di ESO Logs e cure effettive.

type activeShield struct {
	caster    *state.Unit // proprietario risolto al momento dell'applicazione
	abilityID int
	gained    int64
	left      int
}

type shieldTracker struct {
	last   map[int]int // ultimo valore di scudo noto per unitId
	active map[int][]*activeShield
}

func newShieldTracker() *shieldTracker {
	return &shieldTracker{last: map[int]int{}, active: map[int][]*activeShield{}}
}

func (s *shieldTracker) reset() {
	clear(s.last)
	clear(s.active)
}

// observe registra il valore di scudo riportato da uno stato unità.
func (s *shieldTracker) observe(us parser.UnitState) {
	if us.Valid() {
		s.last[us.UnitID] = us.Shield
	}
}

// effect aggiorna gli scudi attivi con un EFFECT_CHANGED.
func (s *shieldTracker) effect(st *state.State, e *parser.EffectChanged) {
	tgt := e.Target
	if !tgt.Valid() {
		return
	}
	switch e.Change {
	case "GAINED", "UPDATED":
		if inc := tgt.Shield - s.last[tgt.UnitID]; inc > 0 {
			if caster := st.Owner(e.Source.UnitID); caster != nil {
				s.add(tgt.UnitID, caster, e.AbilityID, e.Time(), inc)
			}
		}
	case "FADED":
		list := s.active[tgt.UnitID]
		out := list[:0]
		for _, a := range list {
			if a.abilityID != e.AbilityID {
				out = append(out, a)
			}
		}
		s.active[tgt.UnitID] = out
	}
	s.observe(e.Source)
	s.observe(tgt)
}

func (s *shieldTracker) add(target int, caster *state.Unit, ability int, t int64, size int) {
	for _, a := range s.active[target] {
		if a.abilityID == ability && a.caster == caster { // riapplicato: si rinnova
			a.gained, a.left = t, size
			return
		}
	}
	s.active[target] = append(s.active[target], &activeShield{caster: caster, abilityID: ability, gained: t, left: size})
}

// absorb distribuisce amount assorbito sul bersaglio tra gli scudi attivi e
// chiama credit per ogni parte. Restituisce la quota non attribuita.
func (s *shieldTracker) absorb(target, amount int, credit func(caster *state.Unit, v int)) int {
	list := s.active[target]
	if len(list) == 0 {
		return amount
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].gained > list[j].gained })
	for _, a := range list {
		if amount == 0 {
			return 0
		}
		take := min(amount, a.left)
		if take > 0 {
			a.left -= take
			amount -= take
			credit(a.caster, take)
		}
	}
	if amount > 0 { // scudo più grande di quanto stimato
		credit(list[0].caster, amount)
	}
	return 0
}
