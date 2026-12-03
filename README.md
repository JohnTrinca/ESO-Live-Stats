# ESO Meter

Misuratore di danni per The Elder Scrolls Online, leggero e locale. Legge l'`Encounter.log` ufficiale del gioco e mostra DPS e statistiche del gruppo in una pagina web locale, da aprire su un secondo monitor o sul telefono.

Nessun addon obbligatorio, nessun server esterno, nessuna interazione con il client di gioco.

> Stato: in sviluppo. Analisi tecnica in [docs/ANALISI.md](docs/ANALISI.md).

## Uso (anteprima)

1. In gioco, attiva il log con `/encounterlog` (va riattivato a ogni login).
2. Avvia `esometer.exe`.
3. Apri `http://localhost:7777`, oppure come finestra pulita:

   ```
   msedge --app=http://localhost:7777 --window-size=420,600
   ```

## Sviluppo

Requisiti: [Go](https://go.dev/dl/) 1.24 o superiore. Il frontend è HTML/CSS/JS puri in `web/`, senza npm né build step.

```
go run ./cmd/esometer                      # segue Encounter.log (percorso rilevato in automatico)
go run ./cmd/esometer -log <percorso>      # percorso esplicito
go vet ./...
go test ./...
```

Senza essere in gioco:

```
# riepilogo di tutti i fight di un log
go run ./cmd/esometer -replay Log-Esempio/<file> -report -min-duration 60s

# rigioca un log nella pagina web (5x, saltando ai primi 6 minuti e 50 secondi)
go run ./cmd/esometer -replay Log-Esempio/<file> -speed 5 -from 6m50s
```

### Struttura

| Cartella | Contenuto |
|---|---|
| `cmd/esometer/` | eseguibile: flag, config, avvio |
| `internal/tailer/` | lettura incrementale del log |
| `internal/parser/` | tokenizer ed eventi tipizzati |
| `internal/state/` | unità e abilità |
| `internal/fights/` | segmentazione dei fight e aggregatori |
| `internal/server/` | HTTP, SSE, layout |
| `web/` | frontend (incluso nell'exe con `go:embed`) |
| `tools/anonymize/` | estrae frammenti anonimi dai log reali |
| `testdata/` | frammenti di log anonimizzati per i test |
| `Log-Esempio/` | log reali completi, **solo in locale** (in `.gitignore`) |

I log reali contengono nomi e @account di altri giocatori: non vanno mai committati. Per i test usa solo frammenti anonimizzati in `testdata/`.

## Licenza

[MIT](LICENSE)
