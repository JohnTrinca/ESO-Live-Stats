package state

import (
	"testing"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

func apply(t *testing.T, s *State, lines ...string) {
	t.Helper()
	for _, l := range lines {
		ev, err := parser.Parse(l)
		if err != nil {
			t.Fatal(err)
		}
		if ev != nil {
			s.Apply(ev)
		}
	}
}

func TestStateUnitsAndOwner(t *testing.T) {
	s := New()
	apply(t, s,
		`5,BEGIN_LOG,1795637658516,15,"EU Megaserver","en","eso.live.12.1"`,
		`224,ZONE_CHANGED,1121,"Sunspire",VETERAN`,
		`224,UNIT_ADDED,1,PLAYER,T,1,0,F,2,5,"Giocatore 1","@giocatore1",1,50,2290,0,PLAYER_ALLY,T`,
		`195555,UNIT_ADDED,75,MONSTER,F,0,32351,F,0,0,"Ball of Lightning","",0,50,160,1,NPC_ALLY,F`,
		`195556,UNIT_ADDED,76,MONSTER,F,0,1,F,0,0,"Sotto-pet","",0,50,160,75,NPC_ALLY,F`,
		`207105,UNIT_ADDED,90,MONSTER,F,0,88342,T,0,0,"Lokkestiiz","",0,50,160,0,HOSTILE,F`,
		`5538,ABILITY_INFO,16499,"Light Attack (Dual Wield)","/x.dds",T,T`,
	)
	if s.Zone != "Sunspire" || s.Difficulty != "VETERAN" || s.LogStartUnixMs != 1795637658516 {
		t.Errorf("contesto: %+v", s)
	}
	if o := s.Owner(76); o == nil || o.ID != 1 {
		t.Errorf("Owner(76) = %+v, atteso unità 1", o)
	}
	if !s.Unit(1).InGroup() || s.Unit(75).InGroup() {
		t.Error("InGroup errato")
	}
	if u := s.Unit(90); !u.IsBoss || !u.IsHostile() {
		t.Errorf("boss: %+v", u)
	}
	if s.AbilityName(16499) != "Light Attack (Dual Wield)" {
		t.Error("AbilityName")
	}

	// riuso dell'id
	apply(t, s,
		`300000,UNIT_REMOVED,90`,
		`300001,UNIT_ADDED,90,MONSTER,F,0,90392,F,0,0,"Alkosh's Roar","",0,50,160,0,HOSTILE,F`,
	)
	if u := s.Unit(90); u.Name != "Alkosh's Roar" || u.IsBoss {
		t.Errorf("riuso id: %+v", u)
	}

	// nuovo log: tutto azzerato
	apply(t, s, `5,BEGIN_LOG,1795640000000,15,"EU Megaserver","en","eso.live.12.1"`)
	if len(s.Units) != 0 || len(s.Abilities) != 0 || s.Zone != "" {
		t.Error("BEGIN_LOG deve azzerare lo stato")
	}
}
