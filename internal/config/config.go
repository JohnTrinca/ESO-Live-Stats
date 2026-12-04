// Package config legge e crea config.json, accanto all'eseguibile.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Config sono le impostazioni modificabili dall'utente.
type Config struct {
	LogPath        string `json:"logPath"`        // vuoto = rilevamento automatico
	Port           int    `json:"port"`           // porta HTTP
	Bind           string `json:"bind"`           // 127.0.0.1, oppure 0.0.0.0 per il telefono in LAN
	OpenOnStart    bool   `json:"openOnStart"`    // apre la finestra all'avvio
	CombatGraceMs  int64  `json:"combatGraceMs"`  // attesa prima di chiudere un fight
	HistorySize    int    `json:"historySize"`    // fight conclusi tenuti in memoria
	PushIntervalMs int    `json:"pushIntervalMs"` // intervallo minimo degli aggiornamenti alla pagina
}

// Default restituisce le impostazioni predefinite.
func Default() Config {
	return Config{
		Port:           7777,
		Bind:           "127.0.0.1",
		OpenOnStart:    true,
		CombatGraceMs:  3000,
		HistorySize:    20,
		PushIntervalMs: 500,
	}
}

// Load legge path. Se il file non esiste lo crea con i valori predefiniti
// e restituisce created = true. I campi assenti nel file prendono il
// valore predefinito.
func Load(path string) (cfg Config, created bool, err error) {
	cfg = Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, true, Save(path, cfg)
	}
	if err != nil {
		return cfg, false, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		if strings.Contains(err.Error(), "escape") {
			return Default(), false, fmt.Errorf("%s non valido: %w (nei percorsi usa le barre doppie \\\\ oppure /, es. \"D:/Giochi/Encounter.log\")", path, err)
		}
		return Default(), false, fmt.Errorf("%s non valido: %w", path, err)
	}
	return cfg, false, cfg.Validate()
}

// Save scrive cfg in path, leggibile e modificabile a mano.
func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// Validate controlla i valori.
func (c Config) Validate() error {
	switch {
	case c.Port < 1 || c.Port > 65535:
		return fmt.Errorf("port non valida: %d", c.Port)
	case c.Bind == "":
		return errors.New("bind vuoto: usa 127.0.0.1 oppure 0.0.0.0")
	case c.CombatGraceMs < 0 || c.CombatGraceMs > 60_000:
		return fmt.Errorf("combatGraceMs fuori intervallo (0–60000): %d", c.CombatGraceMs)
	case c.HistorySize < 1 || c.HistorySize > 500:
		return fmt.Errorf("historySize fuori intervallo (1–500): %d", c.HistorySize)
	case c.PushIntervalMs < 100 || c.PushIntervalMs > 10_000:
		return fmt.Errorf("pushIntervalMs fuori intervallo (100–10000): %d", c.PushIntervalMs)
	}
	return nil
}
