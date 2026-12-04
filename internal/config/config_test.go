package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCreatesDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg, created, err := Load(path)
	if err != nil || !created || cfg != Default() {
		t.Fatalf("primo avvio: %+v, created %v, err %v", cfg, created, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("config.json non creato")
	}
	cfg2, created2, err := Load(path)
	if err != nil || created2 || cfg2 != cfg {
		t.Fatalf("secondo avvio: %+v, created %v, err %v", cfg2, created2, err)
	}
}

func TestLoadPartialAndInvalid(t *testing.T) {
	dir := t.TempDir()
	partial := filepath.Join(dir, "partial.json")
	os.WriteFile(partial, []byte(`{"port": 8080, "logPath": "D:\\Logs\\Encounter.log"}`), 0o644)
	cfg, _, err := Load(partial)
	if err != nil || cfg.Port != 8080 || cfg.LogPath != `D:\Logs\Encounter.log` || cfg.HistorySize != 20 {
		t.Fatalf("parziale: %+v, %v", cfg, err)
	}

	for name, content := range map[string]string{
		"json": `{"port": `,
		"port": `{"port": 0}`,
		"bind": `{"bind": ""}`,
	} {
		p := filepath.Join(dir, name+".json")
		os.WriteFile(p, []byte(content), 0o644)
		if _, _, err := Load(p); err == nil {
			t.Errorf("%s: atteso errore", name)
		}
	}
}

func TestLoadBackslashHint(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"logPath": "D:\Logs\Encounter.log"}`), 0o644)
	_, _, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "oppure /") {
		t.Errorf("atteso il suggerimento sulle barre: %v", err)
	}
}
