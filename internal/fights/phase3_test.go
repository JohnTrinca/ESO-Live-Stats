package fights

import (
	"fmt"
	"math"
	"testing"
)

var debuffInfo = []string{
	`10,ABILITY_INFO,700,"Major Breach","/a.dds",F,T`,
	`10,ABILITY_INFO,701,"Major Breach","/b.dds",F,T`,
	`10,ABILITY_INFO,702,"Enrage","/c.dds",F,T`,
	`10,ABILITY_INFO,703,"Buff Strano","/d.dds",F,T`,
	`10,EFFECT_INFO,700,DEBUFF,NONE,DEFAULT`,
	`10,EFFECT_INFO,701,DEBUFF,NONE,DEFAULT`,
	`10,EFFECT_INFO,702,DEBUFF,NONE,DEFAULT`,
	`10,EFFECT_INFO,703,BUFF,NONE,DEFAULT`,
}

func TestDebuffUptime(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(debuffInfo...)
	h.feed(
		effect(500, "GAINED", 700, 1, 90, 0), // prima del fight: conta dall'ingaggio
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 100, 0),     // apre il fight e ingaggia il boss
		effect(2000, "GAINED", 701, 2, 90, 0),  // stessa Major Breach, altra fonte
		effect(3000, "FADED", 700, 1, 90, 0),   // resta attiva grazie a 701
		effect(4000, "FADED", 701, 2, 90, 0),   // coperti 1000→4000
		effect(4500, "GAINED", 702, 90, 90, 0), // lanciato dal boss su se stesso: escluso
		effect(4600, "GAINED", 703, 1, 90, 0),  // di tipo BUFF: escluso
		effect(6000, "GAINED", 700, 1, 90, 0),
		hit(9000, "DAMAGE", 1, 90, 100, 0), // fine finestra: 8000 ms
	)
	d := h.tr.Current().Debuffs()
	if d == nil || d.Target != "Lokkestiiz" || d.WindowMs != 8000 {
		t.Fatalf("debuff: %+v", d)
	}
	if len(d.Debuffs) != 1 {
		t.Fatalf("attesa solo Major Breach: %+v", d.Debuffs)
	}
	mb := d.Debuffs[0]
	if mb.Name != "Major Breach" || !mb.Active || math.Abs(mb.Uptime-0.75) > 1e-9 {
		t.Errorf("Major Breach: %+v", mb)
	}

	// il boss muore a 10000: la finestra si chiude lì anche se il fight continua
	h.feed(
		hit(10000, "DIED", 1, 90, 0, 0),
		hit(11000, "DAMAGE", 1, 91, 100, 0),
	)
	d = h.tr.Current().Debuffs()
	mb = d.Debuffs[0]
	if d.WindowMs != 9000 || mb.Active || math.Abs(mb.Uptime-7.0/9.0) > 1e-9 {
		t.Errorf("dopo la morte: finestra %d, %+v", d.WindowMs, mb)
	}
}

// ultLine costruisce un COMBAT_EVENT in cui la sorgente ha ult punti ultimate.
func ultLine(t int64, src, ult int) string {
	return fmt.Sprintf("%d,COMBAT_EVENT,DAMAGE,FIRE,1,10,0,1,42056,%d,100/100,0/0,0/0,%d/500,0/1000,0,0.5,0.5,0.0,90,100/100,0/0,0/0,0/0,0/0,0,0.5,0.5,0.0", t, src, ult)
}

func TestUltimates(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`10,ABILITY_INFO,800,"Aggressive Horn","/h.dds",F,F`,
		ultLine(1000, 1, 400),
		ultLine(1000, 2, 500),
		ultLine(1000, 3, 300), // non nel gruppo
		`1990,BEGIN_CAST,0,F,5,800,1,100/100,0/0,0/0,400/500,0/1000,0,0.5,0.5,0.0,*`,
		ultLine(2000, 1, 20), // ha usato l'ultimate
		ultLine(5000, 2, 500),
	)
	u := h.tr.Ultimates(5000)
	if len(u) != 2 {
		t.Fatalf("ultimate: %+v", u)
	}
	uno, due := u[0], u[1]
	if uno.Name != "Uno" || uno.Ultimate != 20 || uno.LastUsed != "Aggressive Horn" || uno.LastUsedAgo != 3000 || uno.AgeMs != 3000 {
		t.Errorf("Uno: %+v", uno)
	}
	if due.Name != "Due" || due.Percent != 1 || due.LastUsedAgo != -1 {
		t.Errorf("Due: %+v", due)
	}
}
