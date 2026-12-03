package fights

import (
	"fmt"
	"sort"
	"strings"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

// Config regola la segmentazione dei combattimenti.
type Config struct {
	GraceMs     int64 // attesa dopo END_COMBAT e dopo l'ultimo danno prima di chiudere il fight
	HistorySize int   // fight conclusi tenuti in memoria
}

// DefaultConfig restituisce i valori predefiniti.
func DefaultConfig() Config { return Config{GraceMs: 3000, HistorySize: 20} }

// Risultati di COMBAT_EVENT che contano come danno o come cura.
var (
	damageResults = map[string]bool{
		"DAMAGE": true, "CRITICAL_DAMAGE": true,
		"DOT_TICK": true, "DOT_TICK_CRITICAL": true,
		"BLOCKED_DAMAGE": true, "DAMAGE_SHIELDED": true,
	}
	healResults = map[string]bool{
		"HEAL": true, "CRITICAL_HEAL": true,
		"HOT_TICK": true, "HOT_TICK_CRITICAL": true,
	}
)

// PlayerStats accumula i valori di un giocatore in un fight.
type PlayerStats struct {
	Key        string
	Name       string
	Account    string
	PartyIndex int
	ClassID    int
	IsLocal    bool
	Damage     int64
	BossDamage int64
	Healing    int64
	Overheal   int64
	Shielding  int64 // danno assorbito dagli scudi lanciati
	Taken      int64 // danno subito dai nemici

	LightAttacks int // attacchi leggeri (BEGIN_CAST)
	HeavyAttacks int
	Skills       int // skill della barra, senza sinergie, pozioni, schivate…

	abilities map[string]*abilityStat // danno fatto, per nome dell'abilità
	synergies map[string]int          // sinergie usate, per nome
}

// Fight è un combattimento, attivo o concluso.
type Fight struct {
	ID          int
	Zone        string
	StartUnixMs int64 // istante assoluto del primo danno
	Start, End  int64 // primo e ultimo danno del gruppo (ms dall'inizio del log)
	Active      bool
	GroupDamage int64
	BossDamage  int64
	Taken       int64 // danno subito dal gruppo

	OtherShielding        int64 // scudi di unità fuori dal gruppo
	UnattributedShielding int64 // assorbimenti senza scudo noto
	Bosses                []string

	players map[string]*PlayerStats
	enemies map[int]*EnemyStats // per unitId
	deaths  []*Death
	taken   map[takenKey]*takenStat         // danno subito dal gruppo, per abilità e nemico
	buffs   map[string]map[string]*coverage // per giocatore e nome del buff

	resurrections []Resurrection
}

// EnemyStats è l'ultimo stato noto di un nemico nel fight.
type EnemyStats struct {
	UnitID    int
	Name      string
	IsBoss    bool
	Health    int
	MaxHealth int
	Shield    int
	LastSeen  int64 // ms di log
	Dead      bool
	Engaged   bool  // colpito dal gruppo o che colpisce il gruppo
	EngagedAt int64 // ms di log dell'ingaggio
	DiedAt    int64 // ms di log della morte, 0 se vivo

	debuffs map[string]*debuffStat // per nome del debuff
	marks   map[int]int64          // soglie di vita superate (solo boss): % → ms di log
}

// Enemies restituisce i nemici: prima i boss, poi per vita massima.
func (f *Fight) Enemies() []*EnemyStats {
	out := make([]*EnemyStats, 0, len(f.enemies))
	for _, e := range f.enemies {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsBoss != b.IsBoss {
			return a.IsBoss
		}
		if a.MaxHealth != b.MaxHealth {
			return a.MaxHealth > b.MaxHealth
		}
		return a.UnitID < b.UnitID
	})
	return out
}

// DurationMs è la durata usata per il DPS: dal primo all'ultimo danno.
func (f *Fight) DurationMs() int64 { return f.End - f.Start }

// Label è il nome del fight: i boss colpiti, oppure "Trash".
func (f *Fight) Label() string {
	if len(f.Bosses) == 0 {
		return "Trash"
	}
	return strings.Join(f.Bosses, ", ")
}

// Players restituisce i giocatori ordinati per danno decrescente.
func (f *Fight) Players() []*PlayerStats {
	out := make([]*PlayerStats, 0, len(f.players))
	for _, p := range f.players {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Damage != out[j].Damage {
			return out[i].Damage > out[j].Damage
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (f *Fight) player(u *state.Unit) *PlayerStats {
	key := playerKey(u)
	p := f.players[key]
	if p == nil {
		p = &PlayerStats{Key: key}
		f.players[key] = p
	}
	// i dati anagrafici si aggiornano: l'unità può cambiare id durante il fight
	p.Name, p.Account, p.PartyIndex, p.ClassID, p.IsLocal = u.Name, u.Account, u.PartyIndex, u.ClassID, u.IsLocal
	if p.Name == "" {
		p.Name = fmt.Sprintf("Giocatore %d", u.PartyIndex)
	}
	return p
}

func (f *Fight) addBoss(name string) {
	for _, b := range f.Bosses {
		if b == name {
			return
		}
	}
	f.Bosses = append(f.Bosses, name)
}

// Tracker segmenta gli eventi in fight e accumula i valori.
// Va chiamato dopo state.Apply per lo stesso evento. Non è sicuro per
// l'uso concorrente.
type Tracker struct {
	cfg     Config
	st      *state.State
	cur     *Fight
	history []*Fight
	nextID  int

	inCombat     bool
	endCombatAt  int64
	lastActivity int64

	shields *shieldTracker
	recap   *recapBuffer
	debuffs map[int]map[debuffInstance]string // debuff attivi per unità ostile
	buffs   map[int]map[debuffInstance]string // buff seguiti attivi per membro del gruppo
	members map[string]*memberState           // per chiave del giocatore

	synergies map[int]bool      // abilityId delle sinergie (da EFFECT_INFO)
	preCasts  []pendingCast     // cast dei secondi prima del fight
	rezCasts  map[int64]rezCast // resurrezioni in corso, per castTrackId

	// OnEnd, se impostata, viene chiamata alla chiusura di ogni fight.
	OnEnd func(*Fight)
}

// NewTracker crea un tracker che legge le unità da st.
func NewTracker(st *state.State, cfg Config) *Tracker {
	return &Tracker{
		cfg: cfg, st: st, nextID: 1, shields: newShieldTracker(), recap: newRecapBuffer(),
		debuffs: map[int]map[debuffInstance]string{}, buffs: map[int]map[debuffInstance]string{},
		members: map[string]*memberState{}, synergies: map[int]bool{}, rezCasts: map[int64]rezCast{},
	}
}

// Current restituisce il fight attivo, o nil.
func (t *Tracker) Current() *Fight { return t.cur }

// History restituisce i fight conclusi, dal più vecchio al più recente.
func (t *Tracker) History() []*Fight { return t.history }

// Last restituisce il fight attivo o, se non c'è, l'ultimo concluso.
func (t *Tracker) Last() *Fight {
	if t.cur != nil {
		return t.cur
	}
	if n := len(t.history); n > 0 {
		return t.history[n-1]
	}
	return nil
}

// Handle elabora un evento.
func (t *Tracker) Handle(ev parser.Event) {
	if _, ok := ev.(*parser.BeginLog); ok {
		// nuova sessione: il tempo riparte da zero
		t.Flush()
		t.inCombat, t.endCombatAt, t.lastActivity = false, 0, 0
		t.shields.reset()
		t.recap.reset()
		clear(t.debuffs)
		clear(t.buffs)
		clear(t.members)
		clear(t.synergies)
		clear(t.rezCasts)
		t.preCasts = t.preCasts[:0]
		return
	}
	now := ev.Time()
	if t.cur != nil && t.expired(now) {
		t.Flush()
	}
	switch e := ev.(type) {
	case *parser.UnitAdded:
		t.forgetUnit(e.UnitID)
	case *parser.UnitRemoved:
		t.forgetUnit(e.UnitID)
	case *parser.BeginCast:
		t.observeMember(now, e.Source)
		t.observeCast(e)
		t.cast(e)
	case *parser.EndCast:
		t.endCast(e)
	case *parser.EffectInfo:
		if e.SynergyAbilityID != 0 {
			t.synergies[e.SynergyAbilityID] = true
		}
	case *parser.BeginCombat:
		t.inCombat = true
	case *parser.EndCombat:
		t.inCombat = false
		t.endCombatAt = now
	case *parser.CombatEvent:
		switch {
		case e.Result == "DAMAGE_SHIELDED":
			t.damage(e) // scudo di un nemico: conta come danno del gruppo
			t.shielded(e)
			t.incoming(e, "shield")
		case damageResults[e.Result]:
			t.damage(e)
			t.incoming(e, "damage")
		case healResults[e.Result]:
			t.heal(e)
			t.incoming(e, "heal")
		case e.Result == "SOUL_GEM_RESURRECTION_ACCEPTED":
			t.resurrected(now, e.Source.UnitID, e.Target.UnitID, true)
		case e.Result == "DIED" || e.Result == "DIED_XP":
			t.died(e)
		}
		t.shields.observe(e.Source)
		t.shields.observe(e.Target)
		t.observeMember(now, e.Source)
		t.observeMember(now, e.Target)
		t.trackEnemy(now, e.Source)
		t.trackEnemy(now, e.Target)
		if damageResults[e.Result] && t.cur != nil {
			// un nemico che colpisce il gruppo è "in combattimento"
			if en := t.cur.enemies[e.Source.UnitID]; en != nil {
				if tgt := t.st.Unit(e.Target.UnitID); tgt != nil && tgt.InGroup() {
					en.engage(now)
				}
			}
		}
		if (e.Result == "DIED" || e.Result == "DIED_XP") && t.cur != nil {
			if en := t.cur.enemies[e.Target.UnitID]; en != nil {
				if en.DiedAt == 0 {
					en.DiedAt = now
				}
				en.Dead, en.Health = true, 0
			}
		}
	case *parser.EffectChanged:
		t.shields.effect(t.st, e)
		t.observeMember(now, e.Source)
		t.observeMember(now, e.Target)
		t.trackEnemy(now, e.Source)
		t.trackEnemy(now, e.Target)
		t.debuffEffect(e)
		t.buffEffect(e)
	}
}

// shielded attribuisce il danno assorbito da uno scudo su un membro del
// gruppo a chi ha lanciato lo scudo.
func (t *Tracker) shielded(e *parser.CombatEvent) {
	tgt := t.st.Unit(e.Target.UnitID)
	if tgt == nil || !tgt.InGroup() || e.Hit <= 0 {
		return
	}
	f := t.cur
	rest := t.shields.absorb(e.Target.UnitID, e.Hit, func(caster *state.Unit, v int) {
		if f == nil {
			return
		}
		if caster.InGroup() {
			f.player(caster).Shielding += int64(v)
		} else {
			f.OtherShielding += int64(v)
		}
	})
	if f != nil {
		f.UnattributedShielding += int64(rest)
	}
}

// trackEnemy aggiorna la vita di un'unità ostile nel fight attivo.
func (t *Tracker) trackEnemy(now int64, us parser.UnitState) {
	if t.cur == nil || !us.Valid() || us.MaxHealth <= 0 {
		return
	}
	u := t.st.Unit(us.UnitID)
	if u == nil || !u.IsHostile() {
		return
	}
	en := t.cur.enemies[us.UnitID]
	if en == nil || en.Name != u.Name { // id nuovo o riusato
		en = &EnemyStats{UnitID: us.UnitID, Name: u.Name, IsBoss: u.IsBoss}
		t.cur.enemies[us.UnitID] = en
		t.seedDebuffs(en, now)
	}
	en.Health, en.MaxHealth, en.Shield, en.LastSeen = us.Health, us.MaxHealth, us.Shield, now
	dead := us.Health <= 0
	switch {
	case dead && en.DiedAt == 0:
		en.DiedAt = now
	case !dead:
		en.DiedAt = 0
	}
	en.Dead = dead
	en.markPhases(now)
}

// Tick chiude il fight attivo se, al tempo di log now, è scaduto.
// Serve in modalità live quando non arrivano nuovi eventi.
func (t *Tracker) Tick(now int64) {
	if t.cur != nil && t.expired(now) {
		t.Flush()
	}
}

func (t *Tracker) expired(now int64) bool {
	return !t.inCombat && now >= t.endCombatAt+t.cfg.GraceMs && now >= t.lastActivity+t.cfg.GraceMs
}

// Flush chiude il fight attivo, se c'è.
func (t *Tracker) Flush() {
	f := t.cur
	if f == nil {
		return
	}
	t.cur = nil
	f.Active = false
	t.history = append(t.history, f)
	if n := len(t.history) - t.cfg.HistorySize; t.cfg.HistorySize > 0 && n > 0 {
		t.history = append([]*Fight(nil), t.history[n:]...)
	}
	if t.OnEnd != nil {
		t.OnEnd(f)
	}
}

func (t *Tracker) damage(e *parser.CombatEvent) {
	src := t.st.Owner(e.Source.UnitID)
	tgt := t.st.Unit(e.Target.UnitID)
	if src != nil && src.IsHostile() && tgt != nil && tgt.InGroup() && e.Hit > 0 {
		t.taken(e, src, tgt)
		return
	}
	if src == nil || !src.InGroup() || tgt == nil || !tgt.IsHostile() || e.Hit <= 0 {
		return
	}
	now := e.Time()
	f := t.cur
	if f == nil {
		f = &Fight{
			ID:          t.nextID,
			Zone:        t.st.Zone,
			Start:       now,
			StartUnixMs: t.st.LogStartUnixMs + now,
			Active:      true,
			players:     map[string]*PlayerStats{},
			enemies:     map[int]*EnemyStats{},
			taken:       map[takenKey]*takenStat{},
			buffs:       map[string]map[string]*coverage{},
		}
		t.nextID++
		t.cur = f
		t.seedBuffs(f, now)
		t.flushPreCasts(f, now)
	}
	f.End = now
	t.lastActivity = now

	hit := int64(e.Hit)
	p := f.player(src)
	p.Damage += hit
	p.ability(t.st.AbilityName(e.AbilityID)).add(hit, e.Result)
	f.GroupDamage += hit
	if tgt.IsBoss {
		p.BossDamage += hit
		f.BossDamage += hit
		f.addBoss(tgt.Name)
	}
	t.trackEnemy(now, e.Target)
	if en := f.enemies[tgt.ID]; en != nil {
		en.engage(now)
	}
}

func (t *Tracker) heal(e *parser.CombatEvent) {
	f := t.cur
	if f == nil {
		return
	}
	src := t.st.Owner(e.Source.UnitID)
	tgt := t.st.Unit(e.Target.UnitID)
	if src == nil || !src.InGroup() || tgt == nil || !tgt.InGroup() {
		return
	}
	p := f.player(src)
	p.Healing += int64(e.Hit)
	p.Overheal += int64(e.Overflow)
}
