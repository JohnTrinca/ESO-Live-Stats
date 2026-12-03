package parser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrShortLine indica una riga con meno campi del previsto.
var ErrShortLine = errors.New("campi insufficienti")

// Parse trasforma una riga di Encounter.log in un evento tipizzato.
// Restituisce (nil, nil) per righe vuote e per eventi non gestiti, così
// che eventi nuovi introdotti da una patch del gioco vengano ignorati.
// I campi in più in coda sono ignorati.
func Parse(line string) (Event, error) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return nil, nil
	}
	f := SplitFields(line)
	if len(f) < 2 {
		return nil, fmt.Errorf("riga non valida: %q", truncate(line))
	}
	r := reader{f: f, i: 2}
	h := Header{T: r.parseInt64(f[0])}

	var ev Event
	switch f[1] {
	case "COMBAT_EVENT":
		e := &CombatEvent{Header: h}
		e.Result = r.str()
		e.DamageType = r.str()
		e.PowerType = r.int()
		e.Hit = r.int()
		e.Overflow = r.int()
		e.CastTrackID = r.int64()
		e.AbilityID = r.int()
		e.Source = r.unit()
		e.Target = r.target(e.Source)
		ev = e
	case "EFFECT_CHANGED":
		e := &EffectChanged{Header: h}
		e.Change = r.str()
		e.Stacks = r.int()
		e.CastTrackID = r.int64()
		e.AbilityID = r.int()
		e.Source = r.unit()
		e.Target = r.target(e.Source)
		ev = e
	case "BEGIN_CAST":
		e := &BeginCast{Header: h}
		e.DurationMs = r.int()
		e.Channeled = r.bool()
		e.CastTrackID = r.int64()
		e.AbilityID = r.int()
		e.Source = r.unit()
		e.Target = r.target(e.Source)
		ev = e
	case "END_CAST":
		e := &EndCast{Header: h}
		e.Result = r.str()
		e.CastTrackID = r.int64()
		e.AbilityID = r.int()
		if r.more() {
			e.InterruptAbilityID = r.int()
			e.InterruptUnitID = r.int()
		}
		ev = e
	case "UNIT_ADDED":
		e := &UnitAdded{Header: h}
		e.UnitID = r.int()
		e.UnitType = r.str()
		e.IsLocal = r.bool()
		e.PartyIndex = r.int()
		e.MonsterID = r.int()
		e.IsBoss = r.bool()
		e.ClassID = r.int()
		e.RaceID = r.int()
		e.Name = r.str()
		e.Account = r.str()
		e.CharacterID = r.uint64()
		e.Level = r.int()
		e.ChampionPts = r.int()
		e.OwnerID = r.int()
		e.Reaction = r.str()
		e.IsGrouped = r.bool()
		ev = e
	case "UNIT_CHANGED":
		e := &UnitChanged{Header: h}
		e.UnitID = r.int()
		e.ClassID = r.int()
		e.RaceID = r.int()
		e.Name = r.str()
		e.Account = r.str()
		e.CharacterID = r.uint64()
		e.Level = r.int()
		e.ChampionPts = r.int()
		e.OwnerID = r.int()
		e.Reaction = r.str()
		e.IsGrouped = r.bool()
		ev = e
	case "UNIT_REMOVED":
		ev = &UnitRemoved{Header: h, UnitID: r.int()}
	case "ABILITY_INFO":
		e := &AbilityInfo{Header: h}
		e.AbilityID = r.int()
		e.Name = r.str()
		e.Icon = r.str()
		e.Interruptible = r.bool()
		e.Blockable = r.bool()
		ev = e
	case "EFFECT_INFO":
		e := &EffectInfo{Header: h}
		e.AbilityID = r.int()
		e.EffectType = r.str()
		e.StatusEffect = r.str()
		e.Display = r.str()
		if r.more() {
			e.SynergyAbilityID = r.int()
		}
		ev = e
	case "BEGIN_COMBAT":
		ev = &BeginCombat{Header: h}
	case "END_COMBAT":
		ev = &EndCombat{Header: h}
	case "BEGIN_LOG":
		e := &BeginLog{Header: h}
		e.UnixMs = r.int64()
		e.LogVersion = r.int()
		e.Server = r.str()
		e.Language = r.str()
		e.ClientVersion = r.str()
		ev = e
	case "END_LOG":
		ev = &EndLog{Header: h}
	case "ZONE_CHANGED":
		e := &ZoneChanged{Header: h}
		e.ZoneID = r.int()
		e.Name = r.str()
		e.Difficulty = r.str()
		ev = e
	case "MAP_CHANGED":
		e := &MapChanged{Header: h}
		e.MapID = r.int()
		e.Name = r.str()
		e.Texture = r.str()
		ev = e
	default:
		return nil, nil
	}
	if r.err != nil {
		return nil, fmt.Errorf("%s: %w: %q", f[1], r.err, truncate(line))
	}
	return ev, nil
}

func truncate(s string) string {
	if len(s) > 120 {
		return s[:120] + "…"
	}
	return s
}

// reader legge i campi in sequenza e ricorda il primo errore.
type reader struct {
	f   []string
	i   int
	err error
}

func (r *reader) more() bool { return r.i < len(r.f) }

func (r *reader) next() string {
	if r.i >= len(r.f) {
		r.fail(ErrShortLine)
		return ""
	}
	s := r.f[r.i]
	r.i++
	return s
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) str() string { return Unquote(r.next()) }

func (r *reader) bool() bool {
	switch s := r.next(); s {
	case "T":
		return true
	case "F", "":
		return false
	default:
		r.fail(fmt.Errorf("booleano non valido %q", s))
		return false
	}
}

func (r *reader) int() int { return int(r.parseInt64(r.next())) }

func (r *reader) int64() int64 { return r.parseInt64(r.next()) }

func (r *reader) parseInt64(s string) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		r.fail(fmt.Errorf("intero non valido %q", s))
	}
	return v
}

func (r *reader) uint64() uint64 {
	s := r.next()
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		r.fail(fmt.Errorf("intero non valido %q", s))
	}
	return v
}

func (r *reader) float() float32 {
	s := r.next()
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		r.fail(fmt.Errorf("decimale non valido %q", s))
	}
	return float32(v)
}

// pair legge un campo "cur/max".
func (r *reader) pair() (int, int) {
	s := r.next()
	a, b, ok := strings.Cut(s, "/")
	if !ok {
		r.fail(fmt.Errorf("coppia non valida %q", s))
		return 0, 0
	}
	return int(r.parseInt64(a)), int(r.parseInt64(b))
}

// unit legge un blocco stato unità di 10 campi.
func (r *reader) unit() UnitState {
	var u UnitState
	u.UnitID = r.int()
	u.Health, u.MaxHealth = r.pair()
	u.Magicka, u.MaxMagicka = r.pair()
	u.Stamina, u.MaxStamina = r.pair()
	u.Ultimate, u.MaxUltimate = r.pair()
	u.Werewolf, u.MaxWerewolf = r.pair()
	u.Shield = r.int()
	u.X = r.float()
	u.Y = r.float()
	u.Heading = r.float()
	return u
}

// target legge il blocco bersaglio: "*" significa uguale alla sorgente.
func (r *reader) target(src UnitState) UnitState {
	if r.i < len(r.f) && r.f[r.i] == "*" {
		r.i++
		return src
	}
	return r.unit()
}
