package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/JohnTrinca/ESO-Live-Stats/internal/fights"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/meter"
	"github.com/JohnTrinca/ESO-Live-Stats/internal/tailer"
)

func newTestServer(t *testing.T) (*httptest.Server, *meter.Meter) {
	m := meter.New(fights.DefaultConfig(), nil)
	for _, l := range []string{
		`5,BEGIN_LOG,1795637658516,15,"EU Megaserver","en","eso.live.12.1"`,
		`10,ZONE_CHANGED,1121,"Sunspire",VETERAN`,
		`10,UNIT_ADDED,1,PLAYER,T,1,0,F,2,5,"Uno","@uno",111,50,2290,0,PLAYER_ALLY,T`,
		`10,UNIT_ADDED,90,MONSTER,F,0,88342,T,0,0,"Lokkestiiz","",0,50,160,0,HOSTILE,F`,
		`1000,BEGIN_COMBAT`,
		`1000,COMBAT_EVENT,DAMAGE,FIRE,1,500,0,1,42056,1,1/1,0/0,0/0,0/500,0/1000,0,0.5,0.5,0,90,1/1,0/0,0/0,0/0,0/0,0,0.5,0.5,0`,
		`3000,COMBAT_EVENT,DAMAGE,FIRE,1,500,0,1,42056,1,1/1,0/0,0/0,0/500,0/1000,0,0.5,0.5,0,90,1/1,0/0,0/0,0/0,0/0,0,0.5,0.5,0`,
	} {
		m.HandleLine(l)
	}
	s := &Server{
		Meter:        m,
		Source:       func() tailer.Status { return tailer.Status{Path: "x.log", Found: true, CaughtUp: true} },
		Static:       fstest.MapFS{"index.html": {Data: []byte("ok")}},
		Version:      "test",
		PushInterval: 10 * time.Millisecond,
		LayoutsPath:  filepath.Join(t.TempDir(), "layouts.json"),
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts, m
}

func TestState(t *testing.T) {
	ts, _ := newTestServer(t)
	res, err := http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var st State
	if err := json.NewDecoder(res.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if st.Fight == nil || st.Fight.Label != "Lokkestiiz" || !st.Fight.Active || st.Fight.GroupDamage != 1000 || st.Fight.GroupDPS != 500 {
		t.Fatalf("fight: %+v", st.Fight)
	}
	if st.Log.Zone != "Sunspire" || !st.Log.Found {
		t.Errorf("log: %+v", st.Log)
	}

	res2, _ := http.Get(ts.URL + "/api/fights/1")
	if res2.StatusCode != http.StatusOK {
		t.Errorf("/api/fights/1: %d", res2.StatusCode)
	}
	res2.Body.Close()
	res3, _ := http.Get(ts.URL + "/api/fights/99")
	if res3.StatusCode != http.StatusNotFound {
		t.Errorf("/api/fights/99: %d", res3.StatusCode)
	}
	res3.Body.Close()
}

func TestLayouts(t *testing.T) {
	ts, _ := newTestServer(t)
	get := func() string {
		res, err := http.Get(ts.URL + "/api/layouts")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	put := func(body string) int {
		req, _ := http.NewRequest("PUT", ts.URL+"/api/layouts", strings.NewReader(body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := get(); got != emptyLayouts {
		t.Fatalf("iniziale: %s", got)
	}
	want := `{"layouts":[{"name":"Telefono","widgets":[]}]}`
	if code := put(want); code != http.StatusNoContent {
		t.Fatalf("PUT: %d", code)
	}
	if got := get(); got != want {
		t.Fatalf("dopo PUT: %s", got)
	}
	for _, bad := range []string{`[1,2]`, `non json`, ``} {
		if code := put(bad); code != http.StatusBadRequest {
			t.Errorf("PUT %q: %d, atteso 400", bad, code)
		}
	}
}

func TestStream(t *testing.T) {
	ts, m := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/api/stream", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type %q", ct)
	}

	sc := bufio.NewScanner(res.Body)
	sc.Buffer(nil, 1<<20)
	next := func() State {
		t.Helper()
		for sc.Scan() {
			if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				var st State
				if err := json.Unmarshal([]byte(data), &st); err != nil {
					t.Fatal(err)
				}
				return st
			}
		}
		t.Fatalf("stream chiuso: %v", sc.Err())
		return State{}
	}
	if st := next(); st.Fight == nil || st.Fight.GroupDamage != 1000 {
		t.Fatalf("primo evento: %+v", st.Fight)
	}
	m.HandleLine(`4000,COMBAT_EVENT,DAMAGE,FIRE,1,500,0,1,42056,1,1/1,0/0,0/0,0/500,0/1000,0,0.5,0.5,0,90,1/1,0/0,0/0,0/0,0/0,0,0.5,0.5,0`)
	if st := next(); st.Fight.GroupDamage != 1500 {
		t.Fatalf("aggiornamento: %+v", st.Fight)
	}
}
