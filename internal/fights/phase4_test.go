package fights

import (
	"math"
	"testing"
)

func TestTakenAndAbilities(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`10,ABILITY_INFO,42056,"Inner Rage","/a.dds",F,T`,
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 100, 0),
		hit(1500, "CRITICAL_DAMAGE", 1, 90, 300, 0),
		hit(2000, "DAMAGE", 90, 1, 400, 0),
		hit(2100, "DAMAGE", 90, 2, 600, 50), // overkill: conta
		hit(2200, "DAMAGE_SHIELDED", 90, 1, 200, 0),
		hit(2300, "DAMAGE", 3, 1, 999, 0), // non ostile: non conta
		hit(3000, "DAMAGE", 1, 90, 100, 0),
	)
	s := h.tr.Current().Summary()
	if s.Taken != 1250 {
		t.Errorf("danno subito del gruppo %d, atteso 1250", s.Taken)
	}
	var uno PlayerSummary
	for _, p := range s.Players {
		if p.Name == "Uno" {
			uno = p
		}
	}
	if uno.Taken != 600 || math.Abs(uno.DTPS-300) > 1e-9 {
		t.Errorf("Uno: subito %d, DTPS %.1f", uno.Taken, uno.DTPS)
	}
	if len(s.TakenBy) != 2 || s.TakenBy[0].Ability != "Inner Rage" || s.TakenBy[0].Amount != 1050 ||
		s.TakenBy[1].Ability != AbsorbedLabel || s.TakenBy[1].Players != 1 {
		t.Errorf("per abilità: %+v", s.TakenBy)
	}
	if len(uno.Abilities) != 1 || uno.Abilities[0].Damage != 500 || uno.Abilities[0].Hits != 3 ||
		math.Abs(uno.Abilities[0].CritRate-1.0/3) > 1e-9 || uno.Abilities[0].Share != 1 {
		t.Errorf("abilità di Uno: %+v", uno.Abilities)
	}
}

func TestBuffUptime(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`10,ABILITY_INFO,900,"Major Force","/f.dds",F,F`,
		`10,ABILITY_INFO,901,"Passiva","/p.dds",F,F`,
		`10,EFFECT_INFO,900,BUFF,NONE,DEFAULT`,
		`10,EFFECT_INFO,901,BUFF,NONE,DEFAULT`,
		effect(500, "GAINED", 900, 2, 1, 0), // già attivo su Uno prima del fight
		effect(500, "GAINED", 901, 1, 1, 0), // non seguito
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 100, 0),
		hit(1000, "DAMAGE", 2, 90, 100, 0),
		effect(3000, "FADED", 900, 2, 1, 0),
		effect(4000, "GAINED", 900, 1, 2, 0), // su Due da 4000
		hit(5000, "DAMAGE", 1, 90, 100, 0),
	)
	b := h.tr.Current().Buffs()
	if len(b) != 1 || b[0].Name != "Major Force" {
		t.Fatalf("buff: %+v", b)
	}
	// Uno: 1000→3000 = 50%; Due: 4000→5000 = 25%; media 37,5%
	if math.Abs(b[0].Uptime-0.375) > 1e-9 || len(b[0].Players) != 2 {
		t.Errorf("Major Force: %+v", b[0])
	}
}
