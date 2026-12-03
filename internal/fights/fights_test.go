package fights

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/state"
)

type harness struct {
	t  *testing.T
	st *state.State
	tr *Tracker
}

func newHarness(t *testing.T) *harness {
	st := state.New()
	return &harness{t: t, st: st, tr: NewTracker(st, DefaultConfig())}
}

func (h *harness) feed(lines ...string) {
	h.t.Helper()
	for _, l := range lines {
		ev, err := parser.Parse(l)
		if err != nil {
			h.t.Fatal(err)
		}
		if ev != nil {
			h.st.Apply(ev)
			h.tr.Handle(ev)
		}
	}
}

// hit costruisce un COMBAT_EVENT minimale da src a dst.
func hit(t int64, result string, src, dst, value, overflow int) string {
	unit := func(id int) string {
		return fmt.Sprintf("%d,100/100,0/0,0/0,0/500,0/1000,0,0.5,0.5,0.0", id)
	}
	return fmt.Sprintf("%d,COMBAT_EVENT,%s,FIRE,1,%d,%d,1,42056,%s,%s", t, result, value, overflow, unit(src), unit(dst))
}

var setup = []string{
	`5,BEGIN_LOG,1795637658516,15,"EU Megaserver","en","eso.live.12.1"`,
	`10,ZONE_CHANGED,1121,"Sunspire",VETERAN`,
	`10,UNIT_ADDED,1,PLAYER,T,1,0,F,2,5,"Uno","@uno",111,50,2290,0,PLAYER_ALLY,T`,
	`10,UNIT_ADDED,2,PLAYER,F,2,0,F,6,5,"Due","@due",222,50,1173,0,PLAYER_ALLY,T`,
	`10,UNIT_ADDED,3,PLAYER,F,0,0,F,6,5,"Estraneo","@x",333,50,1173,0,PLAYER_ALLY,F`,
	`10,UNIT_ADDED,50,MONSTER,F,0,1,F,0,0,"Pet","",0,50,160,2,NPC_ALLY,F`,
	`10,UNIT_ADDED,90,MONSTER,F,0,88342,T,0,0,"Lokkestiiz","",0,50,160,0,HOSTILE,F`,
	`10,UNIT_ADDED,91,MONSTER,F,0,1,F,0,0,"Add","",0,50,160,0,HOSTILE,F`,
}

func TestDamageAttribution(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 1000, 0),
		hit(2000, "CRITICAL_DAMAGE", 50, 90, 500, 0), // pet di 2
		hit(2500, "DOT_TICK", 2, 91, 300, 0),
		hit(2600, "DAMAGE", 3, 90, 9999, 0), // non nel gruppo
		hit(2700, "DAMAGE", 1, 2, 9999, 0),  // bersaglio alleato
		hit(2800, "DAMAGE", 90, 1, 9999, 0), // danno subito
		hit(2900, "QUEUED", 1, 90, 9999, 0), // risultato non di danno
		hit(3000, "HEAL", 2, 1, 400, 100),
		hit(3000, "HEAL", 2, 91, 400, 0), // cura a un nemico
		hit(5000, "DAMAGE_SHIELDED", 1, 90, 200, 0),
	)
	f := h.tr.Current()
	if f == nil {
		t.Fatal("nessun fight attivo")
	}
	s := f.Summary()
	if s.Label != "Lokkestiiz" || s.DurationMs != 4000 || s.GroupDamage != 2000 || s.BossDamage != 1700 {
		t.Errorf("fight: %+v", s)
	}
	if len(s.Players) != 2 {
		t.Fatalf("giocatori: %+v", s.Players)
	}
	uno, due := s.Players[0], s.Players[1]
	if uno.Name != "Uno" || uno.Damage != 1200 || !uno.IsLocal || math.Abs(uno.DPS-300) > 1e-9 || math.Abs(uno.Share-0.6) > 1e-9 {
		t.Errorf("Uno: %+v", uno)
	}
	if due.Damage != 800 || due.BossDamage != 500 || due.Healing != 400 || due.Overheal != 100 {
		t.Errorf("Due: %+v", due)
	}
	if len(s.Enemies) != 2 || s.Enemies[0].Name != "Lokkestiiz" || !s.Enemies[0].IsBoss || s.Enemies[0].MaxHealth != 100 {
		t.Errorf("nemici: %+v", s.Enemies)
	}

	// morte di un nemico non boss: sparisce dall'elenco
	h.feed(hit(5100, "DIED", 1, 91, 0, 0))
	s = h.tr.Current().Summary()
	if len(s.Enemies) != 1 || s.Enemies[0].Name != "Lokkestiiz" {
		t.Errorf("nemici dopo la morte dell'add: %+v", s.Enemies)
	}
}

// effect costruisce un EFFECT_CHANGED da src a dst con lo scudo del bersaglio.
func effect(t int64, change string, ability, src, dst, shield int) string {
	unit := func(id, sh int) string {
		return fmt.Sprintf("%d,100/100,0/0,0/0,0/500,0/1000,%d,0.5,0.5,0.0", id, sh)
	}
	return fmt.Sprintf("%d,EFFECT_CHANGED,%s,1,1,%d,%s,%s", t, change, ability, unit(src, 0), unit(dst, shield))
}

func TestShieldAttribution(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 100, 0),      // apre il fight
		effect(1100, "GAINED", 500, 2, 1, 300),  // scudo di Due su Uno: 300
		effect(1200, "GAINED", 600, 50, 1, 500), // scudo del pet di Due: +200 (ultimo applicato)
		hit(1300, "DAMAGE_SHIELDED", 90, 1, 250, 0),
		effect(1400, "FADED", 600, 50, 1, 250),
		hit(1500, "DAMAGE_SHIELDED", 90, 1, 100, 0),
		hit(1600, "DAMAGE_SHIELDED", 90, 2, 70, 0), // nessuno scudo noto su Due
	)
	s := h.tr.Current().Summary()
	var due PlayerSummary
	for _, p := range s.Players {
		if p.Name == "Due" {
			due = p
		}
	}
	if due.Shielding != 350 || s.UnattributedShielding != 70 {
		t.Errorf("scudi: Due %d, non attribuiti %d", due.Shielding, s.UnattributedShielding)
	}
}

func TestDeathRecap(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 90, 100, 0),
		hit(1500, "DAMAGE", 90, 2, 40, 0), // fuori dalla finestra di 5 s
		hit(7000, "HEAL", 1, 2, 30, 0),
		hit(8000, "DAMAGE", 91, 2, 60, 0),
		hit(9000, "DIED", 90, 2, 0, 0),
		hit(9000, "CRITICAL_DAMAGE", 90, 2, 90, 20), // nel log il colpo finale segue DIED
		hit(9100, "DIED_XP", 90, 2, 0, 0),           // stessa morte
	)
	s := h.tr.Current().Summary()
	if len(s.Deaths) != 1 || s.Deaths[0].Name != "Due" || s.Deaths[0].Killer != "Lokkestiiz" || s.Deaths[0].OffsetMs != 8000 {
		t.Fatalf("morti: %+v", s.Deaths)
	}
	if s.Deaths[0].Recap != nil {
		t.Error("il riepilogo non deve contenere il recap")
	}
	d, ok := h.tr.Current().Death(1)
	if !ok || len(d.Recap) != 3 {
		t.Fatalf("recap: %+v", d.Recap)
	}
	if r := d.Recap[2]; r.Kind != "damage" || r.Amount != 90 || r.Overflow != 20 || r.OffsetMs != 0 || r.Source != "Lokkestiiz" {
		t.Errorf("colpo finale: %+v", r)
	}
	if d.Recap[0].Kind != "heal" || d.Recap[0].OffsetMs != -2000 {
		t.Errorf("primo evento: %+v", d.Recap[0])
	}
	if _, ok := h.tr.Current().Death(2); ok {
		t.Error("Death(2) non deve esistere")
	}
}

func TestSegmentation(t *testing.T) {
	h := newHarness(t)
	var ended []*Fight
	h.tr.OnEnd = func(f *Fight) { ended = append(ended, f) }
	h.feed(setup...)
	h.feed(
		`1000,BEGIN_COMBAT`,
		hit(1000, "DAMAGE", 1, 91, 100, 0),
		`2000,END_COMBAT`,
		// rientro in combattimento entro il periodo di grazia: stesso fight
		`3000,BEGIN_COMBAT`,
		hit(3500, "DAMAGE", 1, 91, 100, 0),
		`4000,END_COMBAT`,
		`6000,UNIT_REMOVED,91`, // evento qualsiasi prima della scadenza
	)
	if len(ended) != 0 {
		t.Fatalf("fight chiuso troppo presto")
	}
	h.feed(`7000,UNIT_REMOVED,50`) // oltre 4000 + 3000
	if len(ended) != 1 || ended[0].GroupDamage != 200 || ended[0].Label() != "Trash" || ended[0].Active {
		t.Fatalf("segmentazione: %+v", ended)
	}
	// secondo fight, chiuso da Tick
	h.feed(hit(20000, "DAMAGE", 1, 90, 100, 0))
	h.tr.Tick(22000)
	if h.tr.Current() == nil {
		t.Fatal("Tick ha chiuso troppo presto")
	}
	h.tr.Tick(23000)
	if h.tr.Current() != nil || len(h.tr.History()) != 2 || h.tr.Last().ID != 2 {
		t.Fatalf("Tick: %+v", h.tr.History())
	}
}

func TestHistorySize(t *testing.T) {
	st := state.New()
	tr := NewTracker(st, Config{GraceMs: 10, HistorySize: 3})
	h := &harness{t: t, st: st, tr: tr}
	h.feed(setup...)
	for i := range 5 {
		h.feed(hit(int64(1000*(i+1)), "DAMAGE", 1, 91, 1, 0))
	}
	tr.Flush()
	hist := tr.History()
	if len(hist) != 3 || hist[0].ID != 3 || hist[2].ID != 5 {
		t.Fatalf("storico: %d fight, primo id %d", len(hist), hist[0].ID)
	}
}

func TestBeginLogClosesFight(t *testing.T) {
	h := newHarness(t)
	h.feed(setup...)
	h.feed(`1000,BEGIN_COMBAT`, hit(1000, "DAMAGE", 1, 91, 100, 0))
	h.feed(setup[0])
	if h.tr.Current() != nil || len(h.tr.History()) != 1 {
		t.Fatal("BEGIN_LOG deve chiudere il fight")
	}
}

// TestTestdata verifica che i frammenti reali producano fight coerenti.
func TestTestdata(t *testing.T) {
	cases := map[string]string{
		"trash-sunspire.log":             "Trash",
		"lokkestiiz-inizio.log":          "Lokkestiiz",
		"lokkestiiz-morte-giocatore.log": "Trash", // fase in volo: si colpiscono solo gli add
		"lokkestiiz-fine.log":            "Lokkestiiz",
	}
	for name, label := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "testdata", name)
			f, err := os.Open(path)
			if err != nil {
				t.Skip(err)
			}
			defer f.Close()
			h := newHarness(t)
			sc := bufio.NewScanner(f)
			sc.Buffer(nil, 16<<20)
			for sc.Scan() {
				h.feed(sc.Text())
			}
			h.tr.Flush()
			var best *Fight
			for _, f := range h.tr.History() {
				if best == nil || f.GroupDamage > best.GroupDamage {
					best = f
				}
			}
			if best == nil {
				t.Fatal("nessun fight")
			}
			s := best.Summary()
			if s.Label != label {
				t.Errorf("etichetta %q, attesa %q", s.Label, label)
			}
			var share float64
			for _, p := range s.Players {
				share += p.Share
			}
			if len(s.Players) < 8 || len(s.Players) > 12 || math.Abs(share-1) > 1e-6 || s.GroupDPS <= 0 {
				t.Errorf("riepilogo incoerente: %d giocatori, quote %.4f, DPS %.0f", len(s.Players), share, s.GroupDPS)
			}
			if label == "Lokkestiiz" && (s.Debuffs == nil || len(s.Debuffs.Debuffs) == 0) {
				t.Errorf("nessun debuff sul boss: %+v", s.Debuffs)
			}
			if n := len(h.tr.Ultimates(best.End)); n < 8 {
				t.Errorf("ultimate di %d membri", n)
			}
		})
	}
}
