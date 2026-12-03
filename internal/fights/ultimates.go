package fights

import (
	"sort"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

// Ultimate del gruppo: l'ultimo valore visto nello stato unità di ogni
// membro (campo ultimate cur/max), presente in quasi ogni evento che lo
// riguarda. Non dipende dai fight.

// Calo minimo dei punti ultimate che indica l'uso di un'ultimate, e finestra
// in cui cercare il cast corrispondente.
const (
	ultDropMin    = 50
	ultCastWindow = 1500
)

type ultState struct {
	unitID      int
	ult, max    int
	seen        int64
	lastCast    int // abilityId dell'ultimo BEGIN_CAST
	lastCastAt  int64
	usedAbility int
	usedAt      int64
	used        bool
}

// UltimateSummary è lo stato dell'ultimate di un membro del gruppo.
type UltimateSummary struct {
	Name        string  `json:"name"`
	Account     string  `json:"account"`
	IsLocal     bool    `json:"isLocal"`
	ClassID     int     `json:"classId"`
	PartyIndex  int     `json:"partyIndex"`
	Ultimate    int     `json:"ultimate"`
	MaxUltimate int     `json:"maxUltimate"`
	Percent     float64 `json:"percent"` // 0–1
	AgeMs       int64   `json:"ageMs"`   // da quanto non arriva un valore
	LastUsed    string  `json:"lastUsed,omitempty"`
	LastUsedAgo int64   `json:"lastUsedAgoMs"` // -1 se mai visto
}

// observeUlt registra il valore di ultimate di un membro del gruppo.
func (t *Tracker) observeUlt(now int64, us parser.UnitState) {
	if !us.Valid() || us.MaxUltimate <= 0 {
		return
	}
	u := t.st.Unit(us.UnitID)
	if u == nil || !u.InGroup() {
		return
	}
	key := playerKey(u)
	s := t.ults[key]
	if s == nil {
		s = &ultState{ult: us.Ultimate}
		t.ults[key] = s
	}
	if s.ult-us.Ultimate >= ultDropMin {
		s.used, s.usedAt, s.usedAbility = true, now, 0
		if now-s.lastCastAt <= ultCastWindow {
			s.usedAbility = s.lastCast
		}
	}
	s.unitID, s.ult, s.max, s.seen = us.UnitID, us.Ultimate, us.MaxUltimate, now
}

// observeCast ricorda l'ultimo cast di un membro del gruppo, per dare un
// nome all'ultimate usata.
func (t *Tracker) observeCast(e *parser.BeginCast) {
	u := t.st.Unit(e.Source.UnitID)
	if u == nil || !u.InGroup() {
		return
	}
	if s := t.ults[playerKey(u)]; s != nil {
		s.lastCast, s.lastCastAt = e.AbilityID, e.Time()
		if s.used && s.usedAbility == 0 && e.Time()-s.usedAt <= ultCastWindow {
			s.usedAbility = e.AbilityID // il cast può arrivare dopo il calo
		}
	}
}

// Ultimates restituisce l'ultimate dei membri del gruppo, per posizione
// nel gruppo. now è il tempo di log dell'ultimo evento.
func (t *Tracker) Ultimates(now int64) []UltimateSummary {
	out := []UltimateSummary{}
	for key, s := range t.ults {
		u := t.st.Unit(s.unitID)
		if u == nil || !u.InGroup() || playerKey(u) != key {
			continue // uscito dal gruppo o unità non più valida
		}
		us := UltimateSummary{
			Name: u.Name, Account: u.Account, IsLocal: u.IsLocal, ClassID: u.ClassID, PartyIndex: u.PartyIndex,
			Ultimate: s.ult, MaxUltimate: s.max, AgeMs: max(0, now-s.seen), LastUsedAgo: -1,
		}
		if s.max > 0 {
			us.Percent = min(1, float64(s.ult)/float64(s.max))
		}
		if s.used {
			us.LastUsedAgo = max(0, now-s.usedAt)
			if s.usedAbility != 0 {
				us.LastUsed = t.st.AbilityName(s.usedAbility)
			}
		}
		out = append(out, us)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.PartyIndex != b.PartyIndex {
			return a.PartyIndex < b.PartyIndex
		}
		return a.Name < b.Name
	})
	return out
}
