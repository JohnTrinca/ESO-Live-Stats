// Comando anonymize: estrae un frammento piccolo e autosufficiente da un
// Encounter.log reale (Log-Esempio/) e sostituisce nomi, @account e
// characterId dei giocatori con segnaposto stabili, per produrre file di
// test da salvare in testdata/.
//
// Uso:
//
//	go run ./tools/anonymize -in Log-Esempio/x.log -list
//	go run ./tools/anonymize -in Log-Esempio/x.log -fight 3 -out testdata/fight3.log
//	go run ./tools/anonymize -in Log-Esempio/x.log -from 207000 -to 222000 -out testdata/a.log
//
// Il frammento contiene: l'ultimo BEGIN_LOG, ZONE_CHANGED e MAP_CHANGED
// precedenti, le unità ancora presenti all'inizio dell'intervallo, gli
// ABILITY_INFO/EFFECT_INFO usati nell'intervallo, poi tutte le righe
// dell'intervallo. Le righe sono scritte con CRLF, come fa il gioco.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/parser"
)

func main() {
	var (
		in    = flag.String("in", "", "log di origine (obbligatorio)")
		out   = flag.String("out", "", "file di destinazione (vuoto = stdout)")
		list  = flag.Bool("list", false, "elenca i combattimenti (BEGIN_COMBAT/END_COMBAT) ed esce")
		fight = flag.Int("fight", 0, "numero del combattimento da estrarre (vedi -list)")
		from  = flag.Int64("from", -1, "inizio dell'intervallo in ms")
		to    = flag.Int64("to", -1, "fine dell'intervallo in ms")
		pad   = flag.Int64("pad", 2000, "ms aggiunti prima e dopo il combattimento scelto con -fight")
	)
	flag.Parse()
	if *in == "" {
		fail(errors.New("manca -in"))
	}

	if *list || *fight > 0 {
		fights, err := listFights(*in)
		if err != nil {
			fail(err)
		}
		if *list {
			for i, f := range fights {
				fmt.Printf("%3d  %9d – %9d  %6.1f s  %s\n", i+1, f.start, f.end, float64(f.end-f.start)/1000, f.label())
			}
			return
		}
		if *fight > len(fights) {
			fail(fmt.Errorf("combattimento %d inesistente (ce ne sono %d)", *fight, len(fights)))
		}
		f := fights[*fight-1]
		*from, *to = max(0, f.start-*pad), f.end+*pad
	}
	if *from < 0 || *to < *from {
		fail(errors.New("serve -fight N oppure -from e -to validi"))
	}

	w := io.Writer(os.Stdout)
	if *out != "" {
		file, err := os.Create(*out)
		if err != nil {
			fail(err)
		}
		defer file.Close()
		w = file
	}
	n, err := extract(*in, w, *from, *to)
	if err != nil {
		fail(err)
	}
	fmt.Fprintf(os.Stderr, "anonymize: %d righe scritte (%d–%d ms)\n", n, *from, *to)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "anonymize:", err)
	os.Exit(1)
}

// eachLine chiama fn per ogni riga completa del file, senza CR/LF finali.
func eachLine(path string, fn func(line string) bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		if !fn(strings.TrimRight(sc.Text(), "\r")) {
			break
		}
	}
	return sc.Err()
}

func timeOf(fields []string) int64 {
	t, _ := strconv.ParseInt(fields[0], 10, 64)
	return t
}

// --- elenco dei combattimenti ---

type fightInfo struct {
	start, end int64
	bosses     []string
}

func (f fightInfo) label() string {
	if len(f.bosses) == 0 {
		return "Trash"
	}
	return strings.Join(f.bosses, ", ")
}

func listFights(path string) ([]fightInfo, error) {
	type unit struct {
		name string
		boss bool
	}
	units := map[string]unit{}
	var fights []fightInfo
	cur := -1 // indice del combattimento aperto
	seen := map[string]bool{}

	err := eachLine(path, func(line string) bool {
		f := parser.SplitFields(line)
		if len(f) < 2 {
			return true
		}
		switch f[1] {
		case "BEGIN_LOG":
			clear(units)
		case "UNIT_ADDED":
			if len(f) > 10 {
				units[f[2]] = unit{name: parser.Unquote(f[10]), boss: f[7] == "T"}
			}
		case "BEGIN_COMBAT":
			fights = append(fights, fightInfo{start: timeOf(f)})
			cur = len(fights) - 1
			clear(seen)
		case "END_COMBAT":
			if cur >= 0 {
				fights[cur].end = timeOf(f)
				cur = -1
			}
		case "COMBAT_EVENT":
			if cur >= 0 && len(f) > 19 && f[19] != "*" {
				if u, ok := units[f[19]]; ok && u.boss && !seen[u.name] {
					seen[u.name] = true
					fights[cur].bosses = append(fights[cur].bosses, u.name)
				}
			}
		}
		return true
	})
	if cur >= 0 { // combattimento non chiuso a fine file
		fights[cur].end = fights[cur].start
	}
	return fights, err
}

// --- estrazione ---

type kept struct {
	seq  int
	line string
}

func extract(path string, w io.Writer, from, to int64) (int, error) {
	var (
		seq        int
		header     kept
		zone, mapc kept
		units      = map[string]kept{} // UNIT_ADDED per unitId
		changes    = map[string]kept{} // ultimo UNIT_CHANGED per unitId
		abilities  = map[string]kept{}
		effects    = map[string]kept{}
		body       []string
		used       = map[string]bool{} // abilityId usati nell'intervallo
	)

	err := eachLine(path, func(line string) bool {
		seq++
		f := parser.SplitFields(line)
		if len(f) < 2 {
			return true
		}
		t := timeOf(f)
		if t > to {
			return false
		}
		if t >= from && f[1] != "BEGIN_LOG" {
			body = append(body, line)
			markUsed(f, used)
			// le definizioni nell'intervallo sono già nel corpo
			return true
		}
		k := kept{seq, line}
		switch f[1] {
		case "BEGIN_LOG":
			if t >= from {
				// un nuovo log dentro l'intervallo: si ricomincia da qui
				body = nil
				clear(used)
			}
			header, zone, mapc = k, kept{}, kept{}
			clear(units)
			clear(changes)
			clear(abilities)
			clear(effects)
		case "ZONE_CHANGED":
			zone = k
		case "MAP_CHANGED":
			mapc = k
		case "UNIT_ADDED":
			units[f[2]] = k
			delete(changes, f[2])
		case "UNIT_CHANGED":
			changes[f[2]] = k
		case "UNIT_REMOVED":
			delete(units, f[2])
			delete(changes, f[2])
		case "ABILITY_INFO":
			abilities[f[2]] = k
		case "EFFECT_INFO":
			effects[f[2]] = k
		}
		return true
	})
	if err != nil {
		return 0, err
	}
	if header.line == "" {
		return 0, errors.New("nessun BEGIN_LOG prima dell'intervallo")
	}

	pre := []kept{header}
	for _, k := range []kept{zone, mapc} {
		if k.line != "" {
			pre = append(pre, k)
		}
	}
	for _, m := range []map[string]kept{units, changes} {
		for _, k := range m {
			pre = append(pre, k)
		}
	}
	for _, m := range []map[string]kept{abilities, effects} {
		for id, k := range m {
			if used[id] {
				pre = append(pre, k)
			}
		}
	}
	sort.Slice(pre, func(i, j int) bool { return pre[i].seq < pre[j].seq })

	lines := make([]string, 0, len(pre)+len(body))
	for _, k := range pre {
		lines = append(lines, k.line)
	}
	lines = append(lines, body...)

	an := newAnonymizer()
	for i, l := range lines {
		lines[i] = an.line(l)
	}
	if leak := an.leak(lines); leak != "" {
		return 0, fmt.Errorf("il frammento contiene ancora un dato personale (%q): non scritto", leak)
	}

	bw := bufio.NewWriter(w)
	for _, l := range lines {
		bw.WriteString(l)
		bw.WriteString("\r\n")
	}
	return len(lines), bw.Flush()
}

// markUsed registra gli abilityId citati da una riga.
func markUsed(f []string, used map[string]bool) {
	idx := map[string]int{
		"COMBAT_EVENT":   8,
		"BEGIN_CAST":     5,
		"END_CAST":       4,
		"EFFECT_CHANGED": 5,
	}[f[1]]
	if idx > 0 && len(f) > idx {
		used[f[idx]] = true
	}
	if f[1] == "END_CAST" && len(f) > 5 { // abilità che ha interrotto il cast
		used[f[5]] = true
	}
}

// --- anonimizzazione ---

type anonymizer struct {
	chars    map[string]int    // characterId → numero del giocatore
	accounts map[string]string // @account originale → segnaposto
	secrets  []string          // nomi e account originali, per il controllo finale
}

func newAnonymizer() *anonymizer {
	return &anonymizer{chars: map[string]int{}, accounts: map[string]string{}}
}

// line sostituisce nome, @account e characterId nelle righe UNIT_ADDED e
// UNIT_CHANGED dei giocatori (characterId diverso da 0).
func (a *anonymizer) line(l string) string {
	f := parser.SplitFields(l)
	if len(f) < 2 {
		return l
	}
	var name, acc, char int
	switch f[1] {
	case "UNIT_ADDED":
		name, acc, char = 10, 11, 12
	case "UNIT_CHANGED":
		name, acc, char = 5, 6, 7
	default:
		return l
	}
	if len(f) <= char || f[char] == "0" {
		return l
	}
	n, ok := a.chars[f[char]]
	if !ok {
		n = len(a.chars) + 1
		a.chars[f[char]] = n
	}
	if orig := parser.Unquote(f[name]); orig != "" {
		a.secrets = append(a.secrets, orig)
		f[name] = fmt.Sprintf(`"Giocatore %d"`, n)
	}
	if orig := parser.Unquote(f[acc]); orig != "" {
		a.secrets = append(a.secrets, orig)
		p, ok := a.accounts[orig]
		if !ok {
			p = fmt.Sprintf("@giocatore%d", len(a.accounts)+1)
			a.accounts[orig] = p
		}
		f[acc] = `"` + p + `"`
	}
	f[char] = strconv.Itoa(n)
	return strings.Join(f, ",")
}

// leak restituisce il primo nome o account originale ancora presente.
func (a *anonymizer) leak(lines []string) string {
	for _, s := range a.secrets {
		if len(s) < 3 {
			continue
		}
		q := `"` + s + `"`
		for _, l := range lines {
			if strings.Contains(l, q) {
				return s
			}
		}
	}
	return ""
}
