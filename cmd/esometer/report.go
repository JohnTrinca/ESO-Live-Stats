package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/fights"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/meter"
)

// runReport legge tutto il log e stampa un riepilogo per ogni fight.
func runReport(path string, cfg fights.Config, minDurationMs int64, w io.Writer) error {
	var all []fights.Summary
	cfg.HistorySize = 0 // nessun limite
	m := meter.New(cfg, func(f *fights.Fight) { all = append(all, f.Summary()) })
	if err := readLines(path, m.HandleLine); err != nil {
		return err
	}
	m.Flush()

	st := m.Stats()
	fmt.Fprintf(w, "%s: %d righe, %d errori, %d fight\n", path, st.Lines, st.Errors, len(all))
	if st.LastError != "" {
		fmt.Fprintf(w, "ultimo errore: %s\n", st.LastError)
	}
	for _, f := range all {
		if f.DurationMs < minDurationMs {
			continue
		}
		fmt.Fprintf(w, "\n#%d %s — %s — gruppo %s danni, %s DPS\n",
			f.ID, f.Label, formatDuration(f.DurationMs), thousands(f.GroupDamage), thousands(int64(f.GroupDPS)))
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintln(tw, "\tGiocatore\tAccount\tDanno\tDPS\t%\tDanno boss\tCure\tHPS\tScudi\tCure+scudi\tSubito\tMorti\tCPM\tLA/skill\tSinergie\t")
		for i, p := range f.Players {
			syn := 0
			for _, s := range p.Synergies {
				syn += s.Count
			}
			fmt.Fprintf(tw, "%d.\t%s\t%s\t%s\t%s\t%.1f\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%.1f\t%.2f\t%d\t\n", i+1, p.Name, p.Account,
				thousands(p.Damage), thousands(int64(p.DPS)), p.Share*100,
				thousands(p.BossDamage), thousands(p.Healing), thousands(int64(p.HPS)),
				thousands(p.Shielding), thousands(p.Healing+p.Shielding), thousands(p.Taken), p.Deaths,
				p.CPM, p.Weave, syn)
		}
		tw.Flush()
		if d := f.Debuffs; d != nil && len(d.Debuffs) > 0 {
			var parts []string
			for _, db := range d.Debuffs {
				if len(parts) == 16 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s %.0f%%", db.Name, db.Uptime*100))
			}
			fmt.Fprintf(w, "   debuff su %s (%s): %s\n", d.Target, formatDuration(d.WindowMs), strings.Join(parts, ", "))
		}
		if len(f.Buffs) > 0 {
			var parts []string
			for _, b := range f.Buffs {
				if len(parts) == 12 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s %.0f%%", b.Name, b.Uptime*100))
			}
			fmt.Fprintf(w, "   buff medi sul gruppo: %s\n", strings.Join(parts, ", "))
		}
		if len(f.TakenBy) > 0 {
			var parts []string
			for _, tk := range f.TakenBy[:min(5, len(f.TakenBy))] {
				parts = append(parts, fmt.Sprintf("%s (%s) %s", tk.Ability, tk.Source, thousands(tk.Amount)))
			}
			fmt.Fprintf(w, "   danno subito %s: %s\n", thousands(f.Taken), strings.Join(parts, ", "))
		}
		if ph := f.Phases; ph != nil && len(ph.Marks) > 0 {
			var parts []string
			for _, m := range ph.Marks {
				parts = append(parts, fmt.Sprintf("%d%% %s", m.Pct, formatDuration(m.OffsetMs)))
			}
			fmt.Fprintf(w, "   fasi di %s: %s\n", ph.Target, strings.Join(parts, ", "))
		}
		for _, r := range f.Resurrections {
			fmt.Fprintf(w, "   resurrezione a %s: %s → %s (pietra dell'anima: %v)\n", formatDuration(r.OffsetMs), r.By, r.Target, r.SoulGem)
		}
	}
	return nil
}

// readLines chiama fn per ogni riga del file.
func readLines(path string, fn func(string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		fn(sc.Text())
	}
	return sc.Err()
}

func formatDuration(ms int64) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d.%d", s/60, s%60, (ms%1000)/100)
}

// thousands formatta un intero con il punto come separatore delle migliaia.
func thousands(v int64) string {
	s := strconv.FormatInt(v, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
