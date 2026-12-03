package fights

// Summary è la vista serializzabile di un fight (per l'API e il report).
type Summary struct {
	ID          int             `json:"id"`
	Label       string          `json:"label"`
	Zone        string          `json:"zone"`
	StartUnixMs int64           `json:"startUnixMs"`
	DurationMs  int64           `json:"durationMs"`
	GroupDamage int64           `json:"groupDamage"`
	GroupDPS    float64         `json:"groupDps"`
	BossDamage  int64           `json:"bossDamage"`
	Active      bool            `json:"active"`
	Players     []PlayerSummary `json:"players"`
}

// PlayerSummary riassume un giocatore in un fight.
type PlayerSummary struct {
	Name       string  `json:"name"`
	Account    string  `json:"account"`
	IsLocal    bool    `json:"isLocal"`
	ClassID    int     `json:"classId"`
	Damage     int64   `json:"damage"`
	DPS        float64 `json:"dps"`
	Share      float64 `json:"share"`
	BossDamage int64   `json:"bossDamage"`
	Healing    int64   `json:"healing"`
	HPS        float64 `json:"hps"`
	Overheal   int64   `json:"overheal"`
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
	}
	for _, p := range f.Players() {
		ps := PlayerSummary{
			Name: p.Name, Account: p.Account, IsLocal: p.IsLocal, ClassID: p.ClassID,
			Damage: p.Damage, DPS: perSec(p.Damage), BossDamage: p.BossDamage,
			Healing: p.Healing, HPS: perSec(p.Healing), Overheal: p.Overheal,
		}
		if f.GroupDamage > 0 {
			ps.Share = float64(p.Damage) / float64(f.GroupDamage)
		}
		s.Players = append(s.Players, ps)
	}
	return s
}
