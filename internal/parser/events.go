package parser

// Event è un evento di Encounter.log già tipizzato. Il consumatore usa un
// type switch sui tipi concreti definiti in questo file.
type Event interface {
	// Time restituisce il tempo dell'evento in ms dall'inizio del log.
	Time() int64
}

// Header contiene i campi comuni a tutti gli eventi.
type Header struct {
	T int64 // ms dall'inizio del log (BEGIN_LOG)
}

// Time implementa Event.
func (h Header) Time() int64 { return h.T }

// UnitState è il blocco "stato unità" (10 campi) presente in molti eventi.
type UnitState struct {
	UnitID                int
	Health, MaxHealth     int
	Magicka, MaxMagicka   int
	Stamina, MaxStamina   int
	Ultimate, MaxUltimate int
	Werewolf, MaxWerewolf int
	Shield                int
	X, Y                  float32 // normalizzate sulla mappa corrente (0–1)
	Heading               float32 // radianti
}

// Valid indica se il blocco si riferisce a un'unità (UnitID diverso da 0).
func (u UnitState) Valid() bool { return u.UnitID != 0 }

// BeginLog apre una sessione di log: unità e abilità vanno azzerate.
type BeginLog struct {
	Header
	UnixMs        int64 // istante assoluto di T = 0, in ms dall'epoch
	LogVersion    int
	Server        string
	Language      string
	ClientVersion string
}

// EndLog chiude una sessione di log.
type EndLog struct{ Header }

// ZoneChanged indica il cambio di zona (es. un trial).
type ZoneChanged struct {
	Header
	ZoneID     int
	Name       string
	Difficulty string // NONE, NORMAL, VETERAN
}

// MapChanged indica il cambio di mappa (sotto-area di una zona).
type MapChanged struct {
	Header
	MapID   int
	Name    string
	Texture string
}

// BeginCombat: il giocatore locale entra in combattimento.
type BeginCombat struct{ Header }

// EndCombat: il giocatore locale esce dal combattimento.
type EndCombat struct{ Header }

// UnitAdded definisce un'unità. Un UnitID può essere riusato dopo UnitRemoved.
type UnitAdded struct {
	Header
	UnitID      int
	UnitType    string // PLAYER, MONSTER, OBJECT
	IsLocal     bool
	PartyIndex  int // 1–12 nel gruppo, 0 = nessuno
	MonsterID   int
	IsBoss      bool
	ClassID     int
	RaceID      int
	Name        string
	Account     string // @account, vuoto per i non giocatori
	CharacterID uint64 // stabile per personaggio, 0 per i non giocatori
	Level       int
	ChampionPts int
	OwnerID     int    // unità proprietaria (pet, evocazioni), 0 = nessuna
	Reaction    string // PLAYER_ALLY, NPC_ALLY, HOSTILE, NEUTRAL, FRIENDLY
	IsGrouped   bool   // nel gruppo del giocatore locale
}

// UnitChanged aggiorna i dati di un'unità già definita.
type UnitChanged struct {
	Header
	UnitID      int
	ClassID     int
	RaceID      int
	Name        string
	Account     string
	CharacterID uint64
	Level       int
	ChampionPts int
	OwnerID     int
	Reaction    string
	IsGrouped   bool
}

// UnitRemoved rimuove un'unità.
type UnitRemoved struct {
	Header
	UnitID int
}

// AbilityInfo associa un abilityId a nome e icona.
type AbilityInfo struct {
	Header
	AbilityID     int
	Name          string
	Icon          string
	Interruptible bool
	Blockable     bool
}

// EffectInfo descrive un effetto (buff o debuff).
type EffectInfo struct {
	Header
	AbilityID        int
	EffectType       string // BUFF, DEBUFF
	StatusEffect     string // NONE, MAGIC, BLEED, ROOT, SNARE…
	Display          string // DEFAULT, NEVER…
	SynergyAbilityID int    // 0 se assente
}

// CombatEvent è un evento di combattimento (danno, cura, morte, controllo…).
type CombatEvent struct {
	Header
	Result      string // DAMAGE, CRITICAL_DAMAGE, HEAL, DIED…
	DamageType  string // FIRE, MAGIC, GENERIC…
	PowerType   int
	Hit         int // valore del colpo
	Overflow    int // overkill o overheal
	CastTrackID int64
	AbilityID   int
	Source      UnitState
	Target      UnitState // uguale a Source se il log riporta "*"; UnitID 0 se assente
}

// BeginCast indica l'inizio di un cast.
type BeginCast struct {
	Header
	DurationMs  int
	Channeled   bool
	CastTrackID int64
	AbilityID   int
	Source      UnitState
	Target      UnitState
}

// EndCast indica la fine di un cast.
type EndCast struct {
	Header
	Result             string // COMPLETED, PLAYER_CANCELLED, INTERRUPTED
	CastTrackID        int64
	AbilityID          int
	InterruptAbilityID int // 0 se assente
	InterruptUnitID    int // 0 se assente
}

// EffectChanged indica la comparsa, l'aggiornamento o la fine di un effetto.
type EffectChanged struct {
	Header
	Change      string // GAINED, UPDATED, FADED
	Stacks      int
	CastTrackID int64
	AbilityID   int
	Source      UnitState
	Target      UnitState
}
