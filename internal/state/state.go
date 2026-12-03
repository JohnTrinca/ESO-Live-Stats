package state

import "github.com/JohnTrinca/ESO-Live-Stats/internal/parser"

// Unit è un'unità nota (giocatore, mostro, pet, oggetto).
type Unit struct {
	ID          int
	Type        string // PLAYER, MONSTER, OBJECT
	Name        string
	Account     string
	CharacterID uint64
	IsLocal     bool
	PartyIndex  int
	MonsterID   int
	IsBoss      bool
	ClassID     int
	OwnerID     int
	Reaction    string
	IsGrouped   bool
}

// IsPlayer indica un personaggio giocante.
func (u *Unit) IsPlayer() bool { return u.Type == "PLAYER" }

// IsHostile indica un'unità ostile al giocatore locale.
func (u *Unit) IsHostile() bool { return u.Reaction == "HOSTILE" }

// InGroup indica il giocatore locale o un membro del suo gruppo.
func (u *Unit) InGroup() bool { return u.IsPlayer() && (u.IsLocal || u.IsGrouped) }

// Ability descrive un'abilità.
type Ability struct {
	ID   int
	Name string
	Icon string
}

// Effect descrive un effetto (buff o debuff).
type Effect struct {
	ID           int
	Type         string // BUFF, DEBUFF
	StatusEffect string
}

// State contiene le tabelle della sessione di log corrente.
// Non è sicuro per l'uso concorrente.
type State struct {
	LogStartUnixMs int64
	Server         string
	Zone           string
	Difficulty     string
	Map            string
	MapID          int

	Units     map[int]*Unit
	Abilities map[int]*Ability
	Effects   map[int]*Effect
}

// New crea uno stato vuoto.
func New() *State {
	s := &State{}
	s.reset()
	return s
}

func (s *State) reset() {
	*s = State{
		Units:     map[int]*Unit{},
		Abilities: map[int]*Ability{},
		Effects:   map[int]*Effect{},
	}
}

// Apply aggiorna le tabelle con un evento. Gli eventi che non riguardano
// lo stato vengono ignorati.
func (s *State) Apply(ev parser.Event) {
	switch e := ev.(type) {
	case *parser.BeginLog:
		s.reset()
		s.LogStartUnixMs = e.UnixMs
		s.Server = e.Server
	case *parser.ZoneChanged:
		s.Zone, s.Difficulty = e.Name, e.Difficulty
	case *parser.MapChanged:
		s.Map, s.MapID = e.Name, e.MapID
	case *parser.UnitAdded:
		// un UnitID può essere riusato: si sostituisce sempre
		s.Units[e.UnitID] = &Unit{
			ID: e.UnitID, Type: e.UnitType, Name: e.Name, Account: e.Account,
			CharacterID: e.CharacterID, IsLocal: e.IsLocal, PartyIndex: e.PartyIndex,
			MonsterID: e.MonsterID, IsBoss: e.IsBoss, ClassID: e.ClassID,
			OwnerID: e.OwnerID, Reaction: e.Reaction, IsGrouped: e.IsGrouped,
		}
	case *parser.UnitChanged:
		u := s.Units[e.UnitID]
		if u == nil {
			return
		}
		u.ClassID, u.Name, u.Account, u.CharacterID = e.ClassID, e.Name, e.Account, e.CharacterID
		u.OwnerID, u.Reaction, u.IsGrouped = e.OwnerID, e.Reaction, e.IsGrouped
	case *parser.UnitRemoved:
		delete(s.Units, e.UnitID)
	case *parser.AbilityInfo:
		s.Abilities[e.AbilityID] = &Ability{ID: e.AbilityID, Name: e.Name, Icon: e.Icon}
	case *parser.EffectInfo:
		s.Effects[e.AbilityID] = &Effect{ID: e.AbilityID, Type: e.EffectType, StatusEffect: e.StatusEffect}
	}
}

// Unit restituisce l'unità con l'id dato, o nil.
func (s *State) Unit(id int) *Unit { return s.Units[id] }

// Owner risale la catena dei proprietari (pet → evocatore) e restituisce
// l'unità radice. Per un'unità senza proprietario restituisce l'unità stessa.
func (s *State) Owner(id int) *Unit {
	u := s.Units[id]
	for range 8 { // limite di sicurezza contro cicli
		if u == nil || u.OwnerID == 0 || u.OwnerID == u.ID {
			return u
		}
		o := s.Units[u.OwnerID]
		if o == nil {
			return u
		}
		u = o
	}
	return u
}

// AbilityName restituisce il nome di un'abilità, o "" se sconosciuta.
func (s *State) AbilityName(id int) string {
	if a := s.Abilities[id]; a != nil {
		return a.Name
	}
	return ""
}
