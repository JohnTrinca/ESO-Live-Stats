package fights

import (
	"sort"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

// Stato attuale dei membri del gruppo (ultimate, vita, magicka, stamina):
// l'ultimo valore visto nello stato unità, presente in quasi ogni evento
// che li riguarda. Non dipende dai fight.

// Calo minimo dei punti ultimate che indica l'uso di un'ultimate, e finestra
// in cui cercare il cast corrispondente.
const (
	ultDropMin    = 50
	ultCastWindow = 1500
)

type memberState struct {
	unitID int
	us     parser.UnitState
	seen   int64

	lastCast    int // abilityId dell'ultimo BEGIN_CAST
	lastCastAt  int64
	usedAbility int
	usedAt      int64
	used        bool
}

// MemberSummary è lo stato attuale di un membro del gruppo.
type MemberSummary struct {
	Name        string  `json:"name"`
	Account     string  `json:"account"`
	IsLocal     bool    `json:"isLocal"`
	ClassID     int     `json:"classId"`
	PartyIndex  int     `json:"partyIndex"`
	Ultimate    int     `json:"ultimate"`
	MaxUltimate int     `json:"maxUltimate"`
	Percent     float64 `json:"percent"` // ultimate, 0–1
	Health      int     `json:"health"`
	MaxHealth   int     `json:"maxHealth"`
	Magicka     int     `json:"magicka"`
	MaxMagicka  int     `json:"maxMagicka"`
	Stamina     int     `json:"stamina"`
	MaxStamina  int     `json:"maxStamina"`
	AgeMs       int64   `json:"ageMs"` // da quanto non arriva un valore
	LastUsed    string  `json:"lastUsed,omitempty"`
	LastUsedAgo int64   `json:"lastUsedAgoMs"` // -1 se mai visto
}

// observeMember registra lo stato di un membro del gruppo.
func (t *Tracker) observeMember(now int64, us parser.UnitState) {
	if !us.Valid() || us.MaxUltimate <= 0 || us.MaxHealth <= 0 {
		return
	}
	u := t.st.Unit(us.UnitID)
	if u == nil || !u.InGroup() {
		return
	}
	key := playerKey(u)
	s := t.members[key]
	if s == nil {
		s = &memberState{us: us}
		t.members[key] = s
	}
	if s.us.Ultimate-us.Ultimate >= ultDropMin {
		s.used, s.usedAt, s.usedAbility = true, now, 0
		if now-s.lastCastAt <= ultCastWindow {
			s.usedAbility = s.lastCast
		}
	}
	s.unitID, s.us, s.seen = us.UnitID, us, now
}

// observeCast ricorda l'ultimo cast di un membro del gruppo, per dare un
// nome all'ultimate usata.
func (t *Tracker) observeCast(e *parser.BeginCast) {
	u := t.st.Unit(e.Source.UnitID)
	if u == nil || !u.InGroup() {
		return
	}
	if s := t.members[playerKey(u)]; s != nil {
		s.lastCast, s.lastCastAt = e.AbilityID, e.Time()
		if s.used && s.usedAbility == 0 && e.Time()-s.usedAt <= ultCastWindow {
			s.usedAbility = e.AbilityID // il cast può arrivare dopo il calo
		}
	}
}

// Group restituisce lo stato attuale dei membri del gruppo, per posizione
// nel gruppo. now è il tempo di log dell'ultimo evento.
func (t *Tracker) Group(now int64) []MemberSummary {
	out := []MemberSummary{}
	for key, s := range t.members {
		u := t.st.Unit(s.unitID)
		if u == nil || !u.InGroup() || playerKey(u) != key {
			continue // uscito dal gruppo o unità non più valida
		}
		us := s.us
		m := MemberSummary{
			Name: u.Name, Account: u.Account, IsLocal: u.IsLocal, ClassID: u.ClassID, PartyIndex: u.PartyIndex,
			Ultimate: us.Ultimate, MaxUltimate: us.MaxUltimate,
			Health: us.Health, MaxHealth: us.MaxHealth,
			Magicka: us.Magicka, MaxMagicka: us.MaxMagicka,
			Stamina: us.Stamina, MaxStamina: us.MaxStamina,
			AgeMs: max(0, now-s.seen), LastUsedAgo: -1,
		}
		if us.MaxUltimate > 0 {
			m.Percent = min(1, float64(us.Ultimate)/float64(us.MaxUltimate))
		}
		if s.used {
			m.LastUsedAgo = max(0, now-s.usedAt)
			if s.usedAbility != 0 {
				m.LastUsed = t.st.AbilityName(s.usedAbility)
			}
		}
		out = append(out, m)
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
