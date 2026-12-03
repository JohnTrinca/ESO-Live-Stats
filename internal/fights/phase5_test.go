package fights

import (
	"fmt"
	"testing"
)

// castLine costruisce un BEGIN_CAST di src.
func castLine(t int64, track, ability, src int) string {
	return fmt.Sprintf("%d,BEGIN_CAST,0,F,%d,%d,%d,100/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0,*", t, track, ability, src)
}

func TestCastsAndSynergies(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`10,ABILITY_INFO,1,"Light Attack (Ice)","/a.dds",F,F`,
		`10,ABILITY_INFO,2,"Heavy Attack (Ice)","/a.dds",F,F`,
		`10,ABILITY_INFO,3,"Crystal Weapon","/a.dds",F,F`,
		`10,ABILITY_INFO,4,"Bash","/a.dds",F,F`,
		`10,ABILITY_INFO,5,"Restore Magicka","/a.dds",F,F`,
		`10,ABILITY_INFO,6,"Healing Combustion","/a.dds",F,F`,
		`10,EFFECT_INFO,99,BUFF,NONE,NEVER,6`, // concede la sinergia 6
		castLine(100, 1, 3, 1),                // prima del fight: >3 s, non conta
		castLine(8000, 2, 3, 1),               // 2 s prima del primo danno: conta
		`10000,BEGIN_COMBAT`,
		hit(10000, "DAMAGE", 1, 90, 100, 0),
		castLine(11000, 3, 1, 1),
		castLine(12000, 4, 3, 1),
		castLine(13000, 5, 1, 1),
		castLine(14000, 6, 2, 1),
		castLine(15000, 7, 4, 1),
		castLine(16000, 8, 5, 1),
		castLine(17000, 9, 6, 1),
		castLine(17500, 10, 6, 1),
		castLine(18000, 11, 3, 3),           // fuori dal gruppo
		hit(40000, "DAMAGE", 1, 90, 100, 0), // durata 30 s
	)
	s := h.tr.Current().Summary()
	var uno PlayerSummary
	for _, p := range s.Players {
		if p.Name == "Uno" {
			uno = p
		}
	}
	if uno.Skills != 2 || uno.LightAttacks != 2 || uno.HeavyAttacks != 1 {
		t.Errorf("cast di Uno: skill %d, leggeri %d, pesanti %d", uno.Skills, uno.LightAttacks, uno.HeavyAttacks)
	}
	if uno.CPM != 8 || uno.Weave != 1 { // 4 azioni in 30 s
		t.Errorf("CPM %.2f, weave %.2f", uno.CPM, uno.Weave)
	}
	if len(uno.Synergies) != 1 || uno.Synergies[0].Name != "Healing Combustion" || uno.Synergies[0].Count != 2 {
		t.Errorf("sinergie: %+v", uno.Synergies)
	}
}

func TestResurrectionAndPhases(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	boss := func(t int64, hp int) string {
		return fmt.Sprintf("%d,COMBAT_EVENT,DAMAGE,FIRE,1,10,0,1,42056,1,100/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0,90,%d/1000,0/0,0/0,0/0,0/0,0,0.5,0.5,0.0", t, hp)
	}
	h.feed(
		`10,ABILITY_INFO,7,"Resurrect","/r.dds",F,F`,
		`1000,BEGIN_COMBAT`,
		boss(1000, 950),
		boss(3000, 850), // 90%
		boss(6000, 550), // 80, 70, 60%
		`7000,BEGIN_CAST,4000,F,77,7,1,100/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0,2,0/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0`,
		`11000,END_CAST,COMPLETED,77,7`,
		`20000,COMBAT_EVENT,SOUL_GEM_RESURRECTION_ACCEPTED,GENERIC,0,0,0,0,0,1,100/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0,2,0/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0`,
		boss(21000, 500),
	)
	s := h.tr.Current().Summary()
	if len(s.Resurrections) != 1 || s.Resurrections[0].By != "Uno" || s.Resurrections[0].Target != "Due" ||
		!s.Resurrections[0].SoulGem || s.Resurrections[0].OffsetMs != 10000 {
		t.Errorf("resurrezioni: %+v", s.Resurrections)
	}
	ph := s.Phases
	if ph == nil || len(ph.Marks) != 5 || ph.Marks[0].Pct != 90 || ph.Marks[0].OffsetMs != 2000 ||
		ph.Marks[3].Pct != 60 || ph.Marks[3].OffsetMs != 5000 || ph.Marks[4].Pct != 50 {
		t.Fatalf("fasi: %+v", ph)
	}
	// 500 di vita persi in 20 s dall'ingaggio: ne mancano 500, ~20 s
	if ph.EtaMs != 20000 {
		t.Errorf("stima %d ms, attesa 20000", ph.EtaMs)
	}
}
