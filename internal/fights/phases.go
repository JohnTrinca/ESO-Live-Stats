package fights

// Timer e fasi: quando la vita del boss principale scende sotto ogni soglia
// del 10% e una stima del tempo che manca alla sua morte. La vita arriva
// con gli eventi del log, quindi le soglie hanno il suo ritardo (meno di un
// secondo in combattimento).

// Soglie in percentuale, dalla più alta.
var phaseSteps = []int{90, 80, 70, 60, 50, 40, 30, 20, 10}

// markPhases registra le soglie superate dal nemico al tempo now.
func (en *EnemyStats) markPhases(now int64) {
	if !en.IsBoss || en.MaxHealth <= 0 {
		return
	}
	if en.marks == nil {
		en.marks = map[int]int64{}
	}
	pct := float64(en.Health) * 100 / float64(en.MaxHealth)
	for _, step := range phaseSteps {
		if pct <= float64(step) {
			if _, ok := en.marks[step]; !ok {
				en.marks[step] = now
			}
		}
	}
}

// PhaseMark è il momento in cui il boss è sceso sotto una soglia.
type PhaseMark struct {
	Pct      int   `json:"pct"`
	OffsetMs int64 `json:"offsetMs"` // dall'inizio del fight
}

// PhasesSummary è il frame "Timer e fasi".
type PhasesSummary struct {
	Target    string      `json:"target"`
	HealthPct float64     `json:"healthPct"` // 0–1
	Dead      bool        `json:"dead"`
	Marks     []PhaseMark `json:"marks"`
	EtaMs     int64       `json:"etaMs"` // stima del tempo alla morte, -1 se non calcolabile
}

// Phases restituisce le soglie del boss principale, o nil se il fight non
// ha boss.
func (f *Fight) Phases() *PhasesSummary {
	en := f.mainTarget()
	if en == nil || !en.IsBoss || en.MaxHealth <= 0 {
		return nil
	}
	ps := &PhasesSummary{
		Target: en.Name, HealthPct: float64(en.Health) / float64(en.MaxHealth),
		Dead: en.Dead, Marks: []PhaseMark{}, EtaMs: -1,
	}
	for _, step := range phaseSteps {
		if t, ok := en.marks[step]; ok {
			ps.Marks = append(ps.Marks, PhaseMark{Pct: step, OffsetMs: max(0, t-f.Start)})
		}
	}
	// stima lineare: vita tolta dall'ingaggio diviso il tempo trascorso
	lost := en.MaxHealth - en.Health
	elapsed := f.End - en.EngagedAt
	if !en.Dead && en.Engaged && lost > 0 && elapsed > 5000 {
		ps.EtaMs = int64(float64(en.Health) * float64(elapsed) / float64(lost))
	}
	return ps
}
