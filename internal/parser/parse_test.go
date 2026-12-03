package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func mustParse(t *testing.T, line string) Event {
	t.Helper()
	ev, err := Parse(line)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ev == nil {
		t.Fatalf("Parse(%q) = nil", line)
	}
	return ev
}

func TestParseCombatEvent(t *testing.T) {
	line := "207506,COMBAT_EVENT,DAMAGE,FIRE,1,2049,0,24103058,42056," +
		"1,42637/42637,3839/13593,18904/20651,150/500,0/1000,0,0.5213,0.2049,1.7765," +
		"90,3232143/3234192,0/0,0/0,0/0,0/0,0,0.5346,0.2137,0.4930\r\n"
	got := mustParse(t, line).(*CombatEvent)
	want := &CombatEvent{
		Header: Header{T: 207506}, Result: "DAMAGE", DamageType: "FIRE", PowerType: 1,
		Hit: 2049, CastTrackID: 24103058, AbilityID: 42056,
		Source: UnitState{UnitID: 1, Health: 42637, MaxHealth: 42637, Magicka: 3839, MaxMagicka: 13593,
			Stamina: 18904, MaxStamina: 20651, Ultimate: 150, MaxUltimate: 500, MaxWerewolf: 1000,
			X: 0.5213, Y: 0.2049, Heading: 1.7765},
		Target: UnitState{UnitID: 90, Health: 3232143, MaxHealth: 3234192, X: 0.5346, Y: 0.2137, Heading: 0.4930},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseTargetStarAndEmpty(t *testing.T) {
	star := mustParse(t, "578,EFFECT_CHANGED,GAINED,1,24093447,172621,"+
		"1,38082/38082,15377/15377,22435/22435,150/500,0/1000,0,0.5302,0.2374,3.0820,*").(*EffectChanged)
	if star.Target != star.Source || star.Target.UnitID != 1 {
		t.Errorf("'*' deve copiare la sorgente: %+v", star.Target)
	}
	empty := mustParse(t, "1745,BEGIN_CAST,0,F,24101268,121254,"+
		"4,0/0,0/0,0/0,0/0,0/0,0,0.3989,2.2463,0.0000,"+
		"0,0/0,0/0,0/0,0/0,0/0,0,0.0000,0.0000,0.0000").(*BeginCast)
	if empty.Target.Valid() {
		t.Errorf("bersaglio a zero deve essere non valido: %+v", empty.Target)
	}
}

func TestParseUnitAdded(t *testing.T) {
	got := mustParse(t, `195555,UNIT_ADDED,75,MONSTER,F,0,32351,F,0,0,"Ball of Lightning","",0,50,160,1,NPC_ALLY,F`).(*UnitAdded)
	want := &UnitAdded{Header: Header{T: 195555}, UnitID: 75, UnitType: "MONSTER", MonsterID: 32351,
		Name: "Ball of Lightning", Level: 50, ChampionPts: 160, OwnerID: 1, Reaction: "NPC_ALLY"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseOptionalFields(t *testing.T) {
	ec := mustParse(t, "213517,END_CAST,INTERRUPTED,24103591,28628,216814,1").(*EndCast)
	if ec.InterruptAbilityID != 216814 || ec.InterruptUnitID != 1 {
		t.Errorf("END_CAST interrotto: %+v", ec)
	}
	ei := mustParse(t, "189273,EFFECT_INFO,268123,BUFF,NONE,NEVER,252368").(*EffectInfo)
	if ei.SynergyAbilityID != 252368 {
		t.Errorf("EFFECT_INFO sinergia: %+v", ei)
	}
	ai := mustParse(t, `145840,ABILITY_INFO,89953,"Jesters Food: Max H, Reg MS","/esoui/art/icons/a.dds",T,T,EXTRA`).(*AbilityInfo)
	if ai.Name != "Jesters Food: Max H, Reg MS" || !ai.Blockable {
		t.Errorf("ABILITY_INFO: %+v", ai)
	}
}

func TestParseIgnoredAndErrors(t *testing.T) {
	for _, line := range []string{"", "\r\n", "1,HEALTH_REGEN,279,1", "1,SOMETHING_NEW,1,2,3"} {
		if ev, err := Parse(line); ev != nil || err != nil {
			t.Errorf("Parse(%q) = %v, %v; atteso nil, nil", line, ev, err)
		}
	}
	for _, line := range []string{"1,UNIT_REMOVED", "1,UNIT_REMOVED,abc", "x,BEGIN_COMBAT", "garbage"} {
		if _, err := Parse(line); err == nil {
			t.Errorf("Parse(%q): atteso errore", line)
		}
	}
}

// TestParseTestdata legge tutti i frammenti reali: nessuna riga deve dare errore.
func TestParseTestdata(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "*.log"))
	if len(files) == 0 {
		t.Skip("nessun frammento in testdata/")
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			sc.Buffer(nil, 16<<20)
			counts := map[string]int{}
			for n := 1; sc.Scan(); n++ {
				ev, err := Parse(sc.Text())
				if err != nil {
					t.Fatalf("riga %d: %v", n, err)
				}
				if ev != nil {
					counts[reflect.TypeOf(ev).Elem().Name()]++
				}
			}
			if err := sc.Err(); err != nil {
				t.Fatal(err)
			}
			for _, k := range []string{"BeginLog", "UnitAdded", "CombatEvent", "EffectChanged", "BeginCast"} {
				if counts[k] == 0 {
					t.Errorf("nessun evento %s", k)
				}
			}
		})
	}
}

func BenchmarkParseCombatEvent(b *testing.B) {
	line := "207506,COMBAT_EVENT,DAMAGE,FIRE,1,2049,0,24103058,42056," +
		"1,42637/42637,3839/13593,18904/20651,150/500,0/1000,0,0.5213,0.2049,1.7765," +
		"90,3232143/3234192,0/0,0/0,0/0,0/0,0,0.5346,0.2137,0.4930"
	for b.Loop() {
		_, _ = Parse(line)
	}
}
