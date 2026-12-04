# ESO Meter

Misuratore di danni per The Elder Scrolls Online, leggero e locale. Legge l'`Encounter.log` ufficiale del gioco e mostra DPS e statistiche del gruppo in una pagina web locale, da aprire su un secondo monitor o sul telefono.

Nessun addon obbligatorio, nessun server esterno, nessuna interazione con il client di gioco.

> Stato: **pre-release (beta)**. Analisi tecnica in [docs/ANALISI.md](docs/ANALISI.md).

## Installazione

1. Scarica lo zip per il tuo sistema dalla pagina [Releases](https://github.com/JohnTrinca/ESO-Live-Stats/releases) (`esometer-windows-x64.zip` per Windows) ed estrailo in una cartella a tua scelta, ad esempio `Documenti\ESO Meter`.
2. Avvia `esometer.exe` con un doppio clic. Al primo avvio Windows SmartScreen può mostrare «Windows ha protetto il PC», perché l'eseguibile non è firmato: scegli **Ulteriori informazioni → Esegui comunque**.
3. Si apre una finestra di Edge con la dashboard. Lascia aperta anche la console nera: chiudendola si chiude il meter.
4. In gioco, scrivi `/encounterlog` in chat (va ripetuto a ogni login). Il meter si aggancia al log da solo.

Su macOS: dopo l'estrazione, la prima volta apri `esometer` con tasto destro → Apri.

### Impostazioni

Al primo avvio viene creato `config.json` accanto all'eseguibile:

| Campo | Predefinito | Significato |
|---|---|---|
| `logPath` | `""` | percorso di `Encounter.log`; vuoto = rilevamento automatico (Documenti, anche sotto OneDrive) |
| `port` | `7777` | porta della pagina web |
| `bind` | `127.0.0.1` | `0.0.0.0` per aprire la pagina dal telefono in LAN (`http://IP-del-PC:7777`) |
| `openOnStart` | `true` | apre la finestra all'avvio |
| `combatGraceMs` | `3000` | attesa dopo la fine del combattimento prima di chiudere il fight |
| `historySize` | `20` | fight conclusi tenuti in memoria |
| `pushIntervalMs` | `500` | intervallo degli aggiornamenti alla pagina |

I layout della dashboard si salvano in `layouts.json`, nella stessa cartella. Per tornare alle impostazioni predefinite basta cancellare i due file.

### Se il log non viene trovato

All'avvio la console scrive `seguo <percorso>`. Se Encounter.log non c'è, elenca i percorsi provati e resta in attesa che compaia.

1. In gioco scrivi `/encounterlog` in chat: il file viene creato solo dopo, e il comando va ripetuto a ogni login.
2. Se il gioco salva i documenti altrove, apri `config.json` e scrivi il percorso completo in `logPath`. In JSON le barre rovesciate vanno raddoppiate, oppure puoi usare le barre normali:

   ```json
   "logPath": "D:\\Documenti\\Elder Scrolls Online\\live\\Logs\\Encounter.log"
   ```

   ```json
   "logPath": "D:/Documenti/Elder Scrolls Online/live/Logs/Encounter.log"
   ```

   Poi riavvia `esometer.exe`. Per trovare il file, in Esplora risorse cerca `Encounter.log` dentro la cartella `Elder Scrolls Online`.

## Uso

- La dashboard è fatta di frame: Danni, Vita nemici, Cure (con gli scudi), Morti (con il recap degli ultimi 5 secondi), Ultimate del gruppo, Debuff sul boss (copertura % e stato attuale), Danno subito, Risorse alleati, Dettaglio abilità, Buff di gruppo, CPM, Timer e fasi, Sinergie e resurrezioni. Ci sono due layout pronti: «Predefinito» per il combattimento e «Analisi» per i dettagli. Con il pulsante ✎ si spostano, si ridimensionano e si salvano come layout con nome.
- Il menu in alto permette di rivedere i fight precedenti della sessione.
- La pagina si può aprire anche da un normale browser su `http://localhost:7777`.
- Tutto resta sul PC: non c'è nessun server esterno e niente viene inviato a terzi.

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
