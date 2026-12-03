package fights

// Summary è la vista serializzabile di un fight (per l'API e il report).
type Summary struct {
	ID            int             `json:"id"`
	Label         string          `json:"label"`
	Zone          string          `json:"zone"`
	StartUnixMs   int64           `json:"startUnixMs"`
	DurationMs    int64           `json:"durationMs"`
	GroupDamage   int64           `json:"groupDamage"`
	GroupDPS      float64         `json:"groupDps"`
	BossDamage    int64           `json:"bossDamage"`
	Active        bool            `json:"active"`
	Players       []PlayerSummary `json:"players"`
	Enemies       []EnemySummary  `json:"enemies"`
	Deaths        []Death         `json:"deaths"` // senza recap: vedi Fight.Death
	Debuffs       *DebuffsSummary `json:"debuffs,omitempty"`
	Taken         int64           `json:"taken"`             // danno subito dal gruppo
	TakenBy       []TakenSummary  `json:"takenBy,omitempty"` // per abilità nemica
	Buffs         []BuffSummary   `json:"buffs,omitempty"`
	Phases        *PhasesSummary  `json:"phases,omitempty"`
	Resurrections []Resurrection  `json:"resurrections,omitempty"`

	OtherShielding        int64 `json:"otherShielding"`
	UnattributedShielding int64 `json:"unattributedShielding"`
}

// EnemySummary è lo stato di un nemico per il frame "Vita nemici".
type EnemySummary struct {
	Name      string `json:"name"`
	IsBoss    bool   `json:"isBoss"`
	Health    int    `json:"health"`
	MaxHealth int    `json:"maxHealth"`
	Shield    int    `json:"shield"`
	Dead      bool   `json:"dead"`
}

// Header è la versione ridotta di un fight per l'elenco dello storico.
type Header struct {
	ID          int     `json:"id"`
	Label       string  `json:"label"`
	StartUnixMs int64   `json:"startUnixMs"`
	DurationMs  int64   `json:"durationMs"`
	GroupDPS    float64 `json:"groupDps"`
}

// Header restituisce la testata del riepilogo.
func (s Summary) Header() Header {
	return Header{ID: s.ID, Label: s.Label, StartUnixMs: s.StartUnixMs, DurationMs: s.DurationMs, GroupDPS: s.GroupDPS}
}

// Quanti nemici non boss mostrare al massimo, e per quanto tempo dall'ultimo
// evento un nemico vivo resta "in combattimento".
const (
	maxEnemies    = 20
	enemyRecentMs = 10_000
)

// PlayerSummary riassume un giocatore in un fight.
type PlayerSummary struct {
	Name         string           `json:"name"`
	Account      string           `json:"account"`
	IsLocal      bool             `json:"isLocal"`
	ClassID      int              `json:"classId"`
	Damage       int64            `json:"damage"`
	DPS          float64          `json:"dps"`
	Share        float64          `json:"share"`
	BossDamage   int64            `json:"bossDamage"`
	Healing      int64            `json:"healing"`
	HPS          float64          `json:"hps"`
	Overheal     int64            `json:"overheal"`
	Shielding    int64            `json:"shielding"`
	SPS          float64          `json:"sps"`
	Deaths       int              `json:"deaths"`
	Taken        int64            `json:"taken"`
	DTPS         float64          `json:"dtps"`
	Abilities    []AbilitySummary `json:"abilities,omitempty"`
	LightAttacks int              `json:"lightAttacks"`
	HeavyAttacks int              `json:"heavyAttacks"`
	Skills       int              `json:"skills"`
	CPM          float64          `json:"cpm"`   // (skill + attacchi leggeri) al minuto
	Weave        float64          `json:"weave"` // attacchi leggeri per skill
	Synergies    []SynergyCount   `json:"synergies,omitempty"`
}

// Summary calcola DPS, HPS e quote del fight.
func (f *Fight) Summary() Summary {
	d := f.DurationMs()
	perSec := func(v int64) float64 {
		if d <= 0 {
			return 0
		}
		return float64(v) * 1000 / float64(d)
	}
	s := Summary{
		ID: f.ID, Label: f.Label(), Zone: f.Zone, StartUnixMs: f.StartUnixMs,
		DurationMs: d, GroupDamage: f.GroupDamage, GroupDPS: perSec(f.GroupDamage),
		BossDamage: f.BossDamage, Active: f.Active,
		OtherShielding: f.OtherShielding, UnattributedShielding: f.UnattributedShielding,
		Debuffs: f.Debuffs(), Taken: f.Taken, TakenBy: f.takenSummaries(), Buffs: f.Buffs(),
		Phases: f.Phases(), Resurrections: f.resurrections,
	}
	deathsByKey := map[string]int{}
	for _, death := range f.deaths {
		dc := *death
		dc.Recap = nil // il recap si chiede a parte
		s.Deaths = append(s.Deaths, dc)
		deathsByKey[death.playerKey]++
	}
	for _, p := range f.Players() {
		ps := PlayerSummary{
			Name: p.Name, Account: p.Account, IsLocal: p.IsLocal, ClassID: p.ClassID,
			Damage: p.Damage, DPS: perSec(p.Damage), BossDamage: p.BossDamage,
			Healing: p.Healing, HPS: perSec(p.Healing), Overheal: p.Overheal,
			Shielding: p.Shielding, SPS: perSec(p.Shielding), Deaths: deathsByKey[p.Key],
			Taken: p.Taken, DTPS: perSec(p.Taken), Abilities: p.abilitySummaries(d),
			LightAttacks: p.LightAttacks, HeavyAttacks: p.HeavyAttacks, Skills: p.Skills,
			CPM: perSec(int64(p.LightAttacks+p.Skills)) * 60, Synergies: p.synergySummaries(),
		}
		if f.GroupDamage > 0 {
			ps.Share = float64(p.Damage) / float64(f.GroupDamage)
		}
		if p.Skills > 0 {
			ps.Weave = float64(p.LightAttacks) / float64(p.Skills)
		}
		s.Players = append(s.Players, ps)
	}

	// nemici in combattimento con il gruppo (colpiti o che colpiscono):
	// i boss sempre, anche morti; gli altri solo se vivi e visti di recente
	var latest int64
	for _, e := range f.enemies {
		latest = max(latest, e.LastSeen)
	}
	for _, e := range f.Enemies() {
		if !e.Engaged {
			continue
		}
		if !e.IsBoss && (e.Dead || e.LastSeen < latest-enemyRecentMs) {
			continue
		}
		if len(s.Enemies) >= maxEnemies {
			break
		}
		s.Enemies = append(s.Enemies, EnemySummary{
			Name: e.Name, IsBoss: e.IsBoss, Health: e.Health, MaxHealth: e.MaxHealth, Shield: e.Shield, Dead: e.Dead,
		})
	}
	return s
}
