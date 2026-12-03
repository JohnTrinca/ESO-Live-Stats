package tailer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Dimensioni dei blocchi; variabili per poterle ridurre nei test.
var (
	searchChunk int64 = 1 << 20 // ricerca all'indietro di BEGIN_LOG
	readChunk         = 1 << 20 // lettura dei byte nuovi
)

var beginLogMarker = []byte(",BEGIN_LOG,")

// Status descrive lo stato del tailer.
type Status struct {
	Path     string    `json:"path"`
	Found    bool      `json:"found"`    // file aperto
	Size     int64     `json:"size"`     // dimensione all'ultimo controllo
	Offset   int64     `json:"offset"`   // byte letti
	CaughtUp bool      `json:"caughtUp"` // lettura iniziale completata
	LastData time.Time `json:"lastData"` // ultima volta che il file è cresciuto
	Error    string    `json:"error,omitempty"`
}

// Tailer segue Encounter.log mentre il gioco lo scrive.
//
// All'apertura cerca l'ultimo BEGIN_LOG e rilegge da lì (così unità e
// abilità sono note), poi controlla il file ogni Poll. Se il file viene
// troncato, sostituito o eliminato, lo riapre e riparte da BEGIN_LOG.
type Tailer struct {
	Path string
	Poll time.Duration // predefinito 250 ms

	OnLine     func(line string) // ogni riga completa, senza CR/LF
	OnReset    func()            // prima di (ri)leggere il file da BEGIN_LOG
	OnCaughtUp func()            // fine della lettura iniziale
	OnIdle     func()            // a ogni controllo senza dati nuovi

	mu     sync.Mutex
	status Status
}

// Status restituisce una copia dello stato corrente.
func (t *Tailer) Status() Status {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status
}

func (t *Tailer) update(fn func(*Status)) {
	t.mu.Lock()
	fn(&t.status)
	t.mu.Unlock()
}

// Run segue il file fino alla cancellazione di ctx.
func (t *Tailer) Run(ctx context.Context) error {
	poll := t.Poll
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	t.update(func(s *Status) { s.Path = t.Path })
	for {
		err := t.follow(ctx, poll)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		t.update(func(s *Status) {
			s.Found, s.CaughtUp = false, false
			if err != nil && err != errReopen {
				s.Error = err.Error()
			}
		})
		wait := time.Second
		if err == errReopen {
			wait = poll // file troncato o sostituito: si riapre subito
		}
		if !sleep(ctx, wait) {
			return ctx.Err()
		}
	}
}

// errReopen segnala che il file va riaperto (troncato o sostituito).
var errReopen = errors.New("file troncato o sostituito")

func (t *Tailer) follow(ctx context.Context, poll time.Duration) error {
	f, err := os.Open(t.Path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // non ancora creato: si riprova
		}
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	offset, err := findLastBeginLog(f, info.Size())
	if err != nil {
		return err
	}
	if t.OnReset != nil {
		t.OnReset()
	}
	t.update(func(s *Status) {
		*s = Status{Path: t.Path, Found: true, Size: info.Size(), Offset: offset, LastData: time.Now()}
	})

	var partial []byte
	buf := make([]byte, readChunk)
	caughtUp := false
	for {
		cur, err := f.Stat()
		if err != nil {
			return err
		}
		size := cur.Size()
		if size < offset {
			return errReopen
		}
		if pathInfo, err := os.Stat(t.Path); err != nil || !os.SameFile(cur, pathInfo) {
			return errReopen
		}
		if size > offset {
			for offset < size {
				n, err := f.ReadAt(buf[:min(int64(len(buf)), size-offset)], offset)
				if n > 0 {
					offset += int64(n)
					partial = t.emit(append(partial, buf[:n]...))
				}
				if err != nil && err != io.EOF {
					return err
				}
				if n == 0 {
					break
				}
				if ctx.Err() != nil {
					return nil
				}
			}
			t.update(func(s *Status) { s.Size, s.Offset, s.LastData = size, offset, time.Now() })
			if !caughtUp {
				continue // lettura iniziale: controlla subito se è arrivato altro
			}
			if !sleep(ctx, poll) {
				return nil
			}
			continue
		}
		if !caughtUp {
			caughtUp = true
			t.update(func(s *Status) { s.CaughtUp = true })
			if t.OnCaughtUp != nil {
				t.OnCaughtUp()
			}
		} else if t.OnIdle != nil {
			t.OnIdle()
		}
		if !sleep(ctx, poll) {
			return nil
		}
	}
}

// emit invia le righe complete e restituisce il resto (riga incompleta).
func (t *Tailer) emit(data []byte) []byte {
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		line := bytes.TrimRight(data[:i], "\r")
		if len(line) > 0 && t.OnLine != nil {
			t.OnLine(string(line))
		}
		data = data[i+1:]
	}
	// copia per non trattenere il buffer grande
	return append([]byte(nil), data...)
}

// findLastBeginLog restituisce l'offset dell'inizio della riga con
// l'ultimo BEGIN_LOG, o 0 se non c'è.
func findLastBeginLog(r io.ReaderAt, size int64) (int64, error) {
	overlap := int64(len(beginLogMarker) + 32)
	buf := make([]byte, searchChunk)
	end := size
	for end > 0 {
		start := max(0, end-searchChunk)
		chunk := buf[:end-start]
		if _, err := r.ReadAt(chunk, start); err != nil && err != io.EOF {
			return 0, err
		}
		if i := bytes.LastIndex(chunk, beginLogMarker); i >= 0 {
			if j := bytes.LastIndexByte(chunk[:i], '\n'); j >= 0 {
				return start + int64(j) + 1, nil
			}
			if start == 0 {
				return 0, nil
			}
			// l'inizio della riga è nel blocco precedente
			end = start + int64(i) + int64(len(beginLogMarker))
			continue
		}
		if start == 0 {
			break
		}
		end = start + overlap
	}
	return 0, nil
}

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
