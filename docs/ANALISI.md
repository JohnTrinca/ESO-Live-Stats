# ESO Meter — Analisi tecnica

Misuratore di danni per The Elder Scrolls Online, stile Hodor Reflexes, leggero e locale, con interfaccia web visualizzabile su un secondo monitor (o sul telefono). Fonte dati: `Encounter.log` ufficiale del gioco. Nessun addon obbligatorio, nessun server esterno.

> Stato: analisi pre-sviluppo. I punti marcati **[DA VERIFICARE]** vanno confermati su un `Encounter.log` reale prima di scrivere il parser.

---

## 1. Obiettivi e non-obiettivi

**Obiettivi (v1)**
- Leggere `Encounter.log` mentre cresce, con consumo di CPU e RAM trascurabile.
- Calcolare in tempo quasi reale (ritardo = quello di scrittura del gioco, qualche secondo) danni e DPS di ogni membro del gruppo.
- Mostrare il risultato in una pagina web locale (`http://localhost:PORTA`), da aprire come finestra senza barre sul secondo monitor.
- Separare automaticamente i combattimenti e tenere uno storico degli ultimi N.

**Non-obiettivi (v1)**
- Nessun upload, account o server remoto.
- Nessuna interazione con il client di gioco (niente lettura memoria, iniezione, input automatici).
- Minimappa: fuori dalla v1, ma l'architettura deve permetterla (vedi §10).

**Conformità**: il programma legge solo un file che il gioco scrive apposta (`/encounterlog`) e si limita a mostrare dati. È lo stesso modello di ESO Logs, che ZeniMax supporta. Niente automazione.

---

## 2. Perché un'interfaccia web locale (valutazione)

**Pro**
- La finestra si apre su qualunque monitor, e anche su telefono o tablet in LAN se lo abiliti.
- Interfaccia veloce da modificare (HTML/CSS/JS), senza toolkit grafici nativi.
- Backend e frontend separati: la minimappa futura sarà solo un'altra pagina (`/map`) sullo stesso backend.
- Il backend resta minuscolo; il "peso" è solo una scheda del browser.

**Contro / mitigazioni**
- Una finestra di Edge o Chrome occupa circa 100–200 MB di RAM, comunque molto meno di Overwolf e Archon. Usando la modalità app (`msedge --app=http://localhost:PORTA`) si ottiene una finestra pulita, senza schede né barra degli indirizzi.
- Niente "sempre in primo piano" nativo. Su un secondo monitor non serve; se servisse, si valuta in seguito un guscio minimale (WebView2).

**Verdetto**: scelta giusta per questo progetto.

---

## 3. Architettura

```
Encounter.log ──► [Tailer] ──► [Parser] ──► [Stato: unità, abilità] ──► [Aggregatore fight]
                                                                              │
                                                     snapshot ogni ~500 ms    ▼
Browser (localhost / LAN) ◄── SSE /api/stream ◄── [HTTP server + file statici embedded]
```

Un unico processo con i moduli seguenti:

| Modulo | Responsabilità |
|---|---|
| `tailer` | Apre il file in sola lettura condivisa, legge solo i byte nuovi, gestisce righe incomplete, rotazione e troncamento |
| `parser` | Trasforma una riga in un evento tipizzato (tokenizer con virgolette e array `[...]`) |
| `state` | Tabelle `unitId → unità` e `abilityId → abilità`, rigenerate a ogni `BEGIN_LOG` |
| `fights` | Segmenta i combattimenti, accumula danni e cure per sorgente, gestisce lo storico |
| `server` | HTTP: file statici, `GET /api/state` (snapshot), `GET /api/stream` (Server-Sent Events) |
| `web/` | Frontend statico: vista DPS stile Hodor |

### Stack scelto: **Go** (backend) + **HTML/CSS/JS puri** (frontend)

Criterio guida: progetto su GitHub, **semplice da mantenere** e **semplice da installare** per chiunque.

| Opzione | Installazione per l'utente | Note |
|---|---|---|
| **Go** ✅ | Scarica un `.exe` da GitHub Releases e fa doppio clic | Nessun runtime; ~10 MB; frontend incluso nell'eseguibile; build per Windows e Mac dallo stesso codice |
| Python | Deve installare Python, oppure un exe PyInstaller | Gli exe PyInstaller sono pesanti e spesso **segnalati come falsi positivi dagli antivirus** |
| Node.js | Deve installare Node, oppure un exe impacchettato | Eseguibile grande (~50–80 MB) |
| .NET | Exe self-contained ~60 MB o runtime da installare | Solo Windows in pratica |

Motivi della scelta:
- Un unico `.exe` statico con il frontend incluso (`go:embed`): **zero dipendenze** per chi installa.
- RAM bassissima; tailing, server HTTP e SSE nella libreria standard, quindi **nessuna dipendenza Go esterna** da aggiornare.
- Su Windows `os.Open` apre con condivisione in lettura e scrittura, quindi non blocca il gioco che scrive il file.
- Linguaggio semplice e leggibile, adatto a contributi esterni.

**Frontend**: HTML, CSS e JavaScript puri, **senza npm e senza build step**. Chi contribuisce modifica i file in `web/` e ricarica la pagina. Le librerie esterne (solo gridstack.js) sono copiate in `web/vendor/` con la loro licenza.

**Trasporto**: SSE invece di WebSocket, perché il flusso è a senso unico (server → browser), riconnessione automatica, zero dipendenze.

---

## 4. Il file `Encounter.log`

- Posizione predefinita: `%USERPROFILE%\Documents\Elder Scrolls Online\live\Logs\Encounter.log`. Con OneDrive, Documenti può trovarsi in `%USERPROFILE%\OneDrive\Documenti\...`, quindi va rilevato o reso configurabile.
- Si attiva con `/encounterlog` e va riattivato a ogni login.
- Scritto **durante** il gioco, a blocchi (buffer): ritardo di qualche secondo.
- Ogni sessione di log inizia con `BEGIN_LOG`. Il file può arrivare a **diversi GB**.

### Formato (da memoria — **[DA VERIFICARE]** su un file reale)
Righe separate da virgole; il primo campo è il tempo in ms dall'inizio del log, il secondo il tipo di evento. Le stringhe sono tra virgolette (possono contenere virgole); alcuni campi sono array tra `[ ]`.

Eventi rilevanti per la v1:

| Evento | Uso |
|---|---|
| `BEGIN_LOG` / `END_LOG` | Reset delle tabelle e del tempo base (contiene timestamp assoluto e server) |
| `UNIT_ADDED` / `UNIT_CHANGED` / `UNIT_REMOVED` | Unità: tipo (PLAYER/MONSTER/…), nome, @account, raggruppato col giocatore locale, reazione (HOSTILE…), boss, **unità proprietaria** (pet/compagni) |
| `PLAYER_INFO` | Info sul giocatore locale (set, skill) — utile in seguito |
| `ABILITY_INFO` | `abilityId → nome, icona` |
| `BEGIN_COMBAT` / `END_COMBAT` | Inizio e fine combattimento (del giocatore locale) |
| `COMBAT_EVENT` | Risultato (DAMAGE, CRITICAL_DAMAGE, DOT_TICK, …), tipo danno, valore, overflow, abilityId, **stato unità sorgente e bersaglio** |
| `MAP_CHANGED` / `ZONE_CHANGED` | Contesto (nome trial/dungeon); servirà per la minimappa |

Lo **stato unità** incluso negli eventi contiene salute, magicka, stamina, ultimate, scudo e, se confermato, **posizione normalizzata x/y e direzione**: è la base per una futura minimappa.

### Log di esempio
I log reali (trial) sono nella cartella **`/Log-Esempio`** alla radice del progetto. Sono la fonte per verificare tutti i punti [DA VERIFICARE] prima di scrivere il parser.

Regole per il repository pubblico:
- `/Log-Esempio` va in **`.gitignore`**: i log contengono nomi e @account degli altri giocatori del gruppo e possono pesare centinaia di MB (GitHub rifiuta file oltre 100 MB).
- Per i test si estraggono **frammenti piccoli e anonimizzati** (nomi e @account sostituiti da segnaposto) in `testdata/`, che invece va nel repository. Serve uno script `tools/anonymize` che faccia l'estrazione in modo ripetibile.

---

## 5. Tailer — dettagli

- All'avvio **non** leggere tutto il file. Strategia:
  1. Cercare all'indietro, a blocchi di 1 MB, l'ultima occorrenza di `BEGIN_LOG`.
  2. Rileggere da lì a fine file in modalità "veloce": popola le tabelle di unità e abilità senza emettere aggiornamenti. Serve perché unità e abilità sono definite una sola volta, prima di essere usate.
  3. Da quel momento in poi, polling ogni 200–250 ms (più robusto delle notifiche di filesystem su Windows con file aperti da un altro processo).
- Tenere un buffer per l'ultima riga incompleta.
- Se la dimensione diventa minore dell'offset, o il file viene sostituito o eliminato (es. un uploader che lo archivia), riaprire e ripartire da `BEGIN_LOG`.
- Se il file non esiste o non cresce da molto tempo mentre si gioca, l'interfaccia mostra un promemoria: «Hai attivato /encounterlog?».

---

## 6. Logica di calcolo

### Attribuzione
- Si contano solo le sorgenti che sono **giocatori del gruppo** (o il giocatore locale). Danni di pet, evocazioni e compagni vanno all'**unità proprietaria** **[DA VERIFICARE: campo owner in UNIT_ADDED]**.
- Si contano solo i danni verso bersagli **ostili**; i danni a sé stessi o agli alleati sono esclusi.
- Risultati che contano come danno: `DAMAGE`, `CRITICAL_DAMAGE`, `DOT_TICK`, `DOT_TICK_CRITICAL`, `BLOCKED_DAMAGE`, `DAMAGE_SHIELDED` (elenco definitivo da verificare sul file).
- Le cure (`HEAL`, `CRITICAL_HEAL`, `HOT_TICK`, `HOT_TICK_CRITICAL`) si tengono già nel modello dati per una futura vista HPS; l'overflow (overheal) è separato.

### Segmentazione dei combattimenti
- Il fight inizia al primo danno verso un ostile (o con `BEGIN_COMBAT`) e termina dopo `END_COMBAT` più un periodo di grazia configurabile (es. 3 s), per non spezzare i fight durante le transizioni.
- Durata = dal primo all'ultimo evento di danno del gruppo (è il denominatore del DPS, come fa Hodor).
- Il fight è etichettato col boss presente (unità con flag boss) oppure come "Trash".
- Storico degli ultimi 20 fight in memoria, consultabile dall'interfaccia.

### Metriche v1 (stile Hodor)
- Per ogni giocatore: danno totale, DPS, % del gruppo, ordinamento decrescente.
- Totale del gruppo: danno, DPS, durata.
- Opzionale v1.1: DPS solo sul boss rispetto al totale.

### Nomi anonimi
Alcuni giocatori attivano l'opzione che nasconde il nome nel log: vanno mostrati con un'etichetta generica e stabile (es. "Giocatore 3").

---

## 7. API

| Endpoint | Descrizione |
|---|---|
| `GET /` | Vista DPS |
| `GET /api/state` | Snapshot JSON: fight corrente e storico (riassunti) |
| `GET /api/fights/:id` | Dettaglio di un fight (anche per abilità, v1.1) |
| `GET /api/stream?topics=…` | SSE: invia al massimo ogni 500 ms, e solo se sono cambiati, gli aggregati dei topic richiesti (`damage`, `heal`, `enemies`, `deaths`, `cpm`, `ultimates`, `debuffs`, …) |
| `GET /api/fights/:id/deaths/:n` | Recap di una morte: ultimi ~5 s di eventi in entrata |
| `GET/PUT /api/layouts` | Lettura e salvataggio dei layout della dashboard |
| `GET /api/health` | Stato del tailer: file trovato, ultima riga letta, ritardo stimato |

Esempio di payload del fight corrente:
```json
{
  "fight": { "id": 42, "label": "Lokkestiiz", "durationMs": 81234, "groupDamage": 9123456, "groupDps": 112311, "active": true },
  "players": [
    { "name": "Nome", "account": "@account", "damage": 2345678, "dps": 28876, "share": 0.257 }
  ],
  "log": { "path": "...", "lagMs": 2300, "ok": true }
}
```

---

## 8. Frontend — dashboard a frame personalizzabile

### 8.1 Concetto
La pagina è una **griglia di frame** (widget) che si possono aggiungere, rimuovere, spostare e ridimensionare. La disposizione si salva in **layout** con un nome (es. "Trial DD", "Healer", "Telefono") e si passa dall'uno all'altro con un menu.

- Griglia: **gridstack.js** (MIT, senza framework) per trascinamento e ridimensionamento.
- **Modalità modifica** attivabile con un pulsante: fuori da questa modalità la pagina è pulita, senza maniglie né pulsanti.
- Ogni frame ha le proprie impostazioni (ingranaggio): righe massime, filtri, fight corrente o storico, scala del testo.
- I layout si salvano **sul backend** (`layouts.json`), così PC e telefono condividono le stesse configurazioni; `localStorage` serve solo da cache.
- Barra di stato globale, sempre visibile: fight attivo o concluso con timer, ritardo del log, avviso se `/encounterlog` sembra spento, selettore del fight (corrente o storico).
- Avvio come finestra app: `msedge --app=http://localhost:PORTA --window-size=420,600`. Un layout specifico si apre con `?layout=Telefono`.

### 8.2 Architettura dei frame
- **Registro dei widget** nel frontend: ogni widget dichiara `id`, `titolo`, `topic` di dati che gli servono, impostazioni predefinite e funzione di rendering.
- Il backend calcola **tutti** gli aggregati in un'unica passata sugli eventi (costo trascurabile). Lo stream SSE invia solo i topic richiesti dalla pagina (`/api/stream?topics=damage,heal,deaths`), così il telefono riceve meno dati.
- Aggiungere un frame nuovo = un aggregatore lato backend + un widget lato frontend, senza toccare il resto.

### 8.3 Catalogo dei frame

Legenda fattibilità: ✅ dati certamente nel log · ⚠️ dati presenti ma con limiti o campi da verificare.

| Frame | Contenuto | Fonte nel log | Note |
|---|---|---|---|
| **Vita nemici** ✅ | Barra HP di boss ed elite in combattimento, %, HP assoluti, eventuale scudo | Stato unità del bersaglio in `COMBAT_EVENT` | Aggiornata a ogni colpo (in combattimento molto spesso), ma con il ritardo del log: buona come panoramica, **non** per cronometrare soglie di fase al secondo. Filtro: solo boss / boss + elite / tutti |
| **Danno alleati** ✅ | Barre DPS stile Hodor, totale, %, DPS sul boss vs totale | `COMBAT_EVENT` | Frame principale (v1) |
| **Healing alleati** ✅ | HPS, cure effettive vs overheal, opzionale scudi assegnati | `COMBAT_EVENT` (HEAL, HOT_TICK…, overflow) | Gli scudi non sono cure: vanno in una colonna separata, ricavata dai danni assorbiti (`DAMAGE_SHIELDED`) **[DA VERIFICARE]** |
| **Morti + causa** ✅ | Elenco morti con ora nel fight, abilità e sorgente del colpo finale; clic → **death recap** con gli ultimi ~5 s di danni subiti e cure ricevute | `COMBAT_EVENT` con risultato DIED / KILLING_BLOW + buffer circolare dei danni in entrata per ogni giocatore | Il recap è il vero valore aggiunto: spiega *perché* è morto (meccanica, picco di danno, nessuna cura) |
| **CPM** ⚠️ | Azioni al minuto per giocatore, separate in skill e attacchi leggeri, rapporto di weaving | `BEGIN_CAST` per le skill; per gli attacchi leggeri i colpi con l'abilityId dell'attacco leggero | Da verificare: (1) che i cast vengano registrati per **tutti** i membri del gruppo e non solo per il giocatore locale; (2) come appaiono gli attacchi leggeri. Definire il "CPM" in modo esplicito: in ESO di solito si intende skill + attacchi leggeri |

### 8.4 Frame aggiuntivi (approvati, tutti nel perimetro del progetto)

| Frame | Contenuto | Fonte | Priorità |
|---|---|---|---|
| **Ultimate del gruppo** ⚠️ | Punti ultimate di ogni membro (barra o %) | Stato unità (campo ultimate) **[DA VERIFICARE]** | Alta: è l'altra funzione chiave di Hodor. Il ritardo di qualche secondo la rende adatta a pianificare, meno a coordinare al secondo |
| **Debuff sul boss** ✅ | Copertura % e stato attuale di Major/Minor Breach, Brittle, Off-Balance, Crusher, Alkosh, ecc. | `EFFECT_CHANGED` sul bersaglio | Alta: molto usato nei trial, ESO Logs lo mostra solo dopo il fight |
| **Buff di gruppo** ✅ | Copertura di Major Courage, Force, Slayer, Resolve… per giocatore | `EFFECT_CHANGED` | Media |
| **Danno subito** ✅ | Danno in entrata per giocatore e per abilità nemica | `COMBAT_EVENT` | Media: utile a tank e healer, complementare alle morti |
| **Risorse alleati** ⚠️ | Magicka e stamina di ogni membro | Stato unità | Media, utile agli healer per vedere chi è a secco |
| **Dettaglio abilità** ✅ | Danno per skill del giocatore selezionato (stile Combat Metrics) | `COMBAT_EVENT` + `ABILITY_INFO` | Media |
| **Timer e fasi** ✅ | Durata del fight, cronologia dei fight, tempo per fase (soglie di HP del boss) | Derivato | Bassa |
| **Sinergie e resurrezioni** ⚠️ | Chi ha usato quali sinergie, chi ha resuscitato chi | `COMBAT_EVENT` / `EFFECT_CHANGED` | Bassa |
| **Radar del gruppo** ⚠️ | Posizioni relative del gruppo e del boss (vedi §10) | Stato unità (x/y) | Futuro |

### 8.5 Priorità di sviluppo dei frame
1. Danno alleati, Vita nemici, barra di stato (v1)
2. Morti + causa con recap, Healing alleati (con scudi in colonna separata)
3. Ultimate del gruppo, Debuff sul boss
4. Danno subito, Risorse alleati, Dettaglio abilità, Buff di gruppo
5. CPM (dopo aver verificato i dati sul log reale), Timer e fasi, Sinergie e resurrezioni
6. Radar del gruppo (§10)

---

## 9. Configurazione e distribuzione

- `config.json` accanto all'eseguibile, creato al primo avvio:
  - `logPath` (predefinito: rilevamento automatico Documenti/OneDrive)
  - `port` (es. 7777)
  - `bind`: `127.0.0.1` predefinito; `0.0.0.0` solo se si vuole l'accesso dal telefono in LAN (attenzione al firewall di Windows)
  - `combatGraceMs`, `historySize`, `pushIntervalMs`
- Opzione `--open` per aprire automaticamente la finestra app di Edge.
- Opzione `--replay file.log` per rigiocare un log a velocità reale o accelerata: è fondamentale per sviluppare la UI senza essere in gioco.
### Distribuzione via GitHub
- **GitHub Releases**: per ogni tag `vX.Y.Z`, una GitHub Action compila e pubblica automaticamente:
  - `esometer-windows-x64.zip` (exe + README breve)
  - `esometer-macos-arm64.zip` e `esometer-macos-x64.zip` (ESO esiste anche su Mac; percorso log `~/Documents/Elder Scrolls Online/live/Logs`)
- **Installazione per l'utente**: scarica lo zip, estrae, doppio clic. Al primo avvio crea `config.json`, trova il log e apre la finestra nel browser.
- **CI**: un'altra Action esegue `go vet` e `go test` a ogni push e pull request.
- **Avviso Windows SmartScreen**: un exe non firmato mostra "Windows ha protetto il PC" al primo avvio. Il README spiega come procedere ("Ulteriori informazioni → Esegui comunque"). La firma del codice si valuta solo se il progetto cresce.
- **Controllo aggiornamenti** (opzionale, disattivabile): all'avvio interroga l'API pubblica delle Releases e mostra un avviso nella barra di stato se esiste una versione più recente. Nessun aggiornamento automatico.
- In seguito, se utile: pacchetti per `winget` o `scoop`.
- Icona nella system tray: rimandata a una versione successiva.
- Licenza: **MIT**.

---

## 10. Estensione futura: minimappa via log

Se si conferma che lo stato unità contiene x/y normalizzati e la direzione:
- Nuova pagina `/map` sullo stesso backend; il canale SSE invia anche le posizioni del gruppo.
- Contesto mappa da `MAP_CHANGED` (id e nome mappa).
- Problema aperto: **le immagini delle mappe**. Estrarle dai file del gioco o prenderle da siti terzi pone questioni di licenza da valutare. In alternativa si parte con un radar astratto senza immagine di sfondo (punti del gruppo, boss, direzione).
- Limite intrinseco: stesso ritardo di qualche secondo, e posizioni aggiornate solo quando avvengono eventi. Adatto come radar di gruppo nei trial, non come mappa di navigazione.

---

## 11. Struttura del progetto (Go)

```
eso-meter/
├── .github/workflows/          # ci.yml (test), release.yml (build + Releases)
├── cmd/esometer/main.go        # flag, config, avvio
├── internal/tailer/            # lettura incrementale + ricerca BEGIN_LOG
├── internal/parser/            # tokenizer + eventi tipizzati
├── internal/state/             # unità, abilità
├── internal/fights/            # segmentazione + aggregatori (un file per frame)
├── internal/server/            # HTTP, SSE, layout, embed
├── web/                        # index.html, app.js, style.css
│   ├── widgets/                # un file JS per frame
│   └── vendor/                 # gridstack.js (+ licenza)
├── tools/anonymize/            # estrae frammenti anonimi da Log-Esempio → testdata
├── testdata/                   # frammenti anonimizzati (nel repository)
├── Log-Esempio/                # log reali completi (in .gitignore)
├── docs/ANALISI.md             # questo documento
├── LICENSE                     # MIT
└── README.md                   # installazione per utenti + guida per contributori
```

---

## 12. Piano di lavoro

| # | Milestone | Criterio di completamento |
|---|---|---|
| M0 | Analisi dei log in `/Log-Esempio` | Formato documentato in `docs/FORMATO-LOG.md`, punti [DA VERIFICARE] risolti, primi frammenti anonimizzati in `testdata/` |
| M1 | Parser + test | Tutti gli eventi rilevanti letti correttamente dai frammenti di `testdata/` |
| M2 | Stato + aggregatore + CLI | `esometer --replay` stampa danni e DPS per fight, coerenti con ESO Logs o Hodor sullo stesso fight (tolleranza ±2%) |
| M3 | Tailer live | Aggiornamenti in gioco con ritardo pari a quello di scrittura; gestisce file da più GB e la rotazione |
| M4 | Server + SSE + dashboard | Griglia con modalità modifica e layout salvati; frame Danno alleati e Vita nemici; storico dei fight |
| M4b | Frame fase 2–3 | Morti + recap, Healing, Ultimate, Debuff sul boss |
| M5 | Config, packaging e release | Rilevamento automatico del percorso, `--open`, GitHub Actions per CI e Releases (Windows + Mac), README di installazione |
| M5b | Frame fase 4 | Danno subito, Risorse alleati, Dettaglio abilità, Buff di gruppo |
| M6 | Frame fase 5–6 | CPM, Timer e fasi, Sinergie e resurrezioni; poi radar del gruppo |

---

## 13. Rischi e domande aperte

- **Formato del log**: ricostruito a memoria, va verificato (M0). È il rischio principale per le stime.
- **Ritardo di scrittura**: da misurare; se fosse troppo alto per l'uso in trial, non dipende da noi.
- **Validazione dei numeri**: confrontare con ESO Logs sullo stesso log, per capire quali risultati contare e come gestire i pet.
- **Aggiornamenti del gioco**: le patch possono aggiungere campi o eventi; il parser deve ignorare i campi in più senza rompersi e avere una versione minima supportata.
- **Auto-attivazione di `/encounterlog`**: verificare se esiste una funzione dell'API addon per attivarlo all'accesso. Se sì, un micro-addon opzionale eliminerebbe la dimenticanza più comune.
- **Cast e stato degli altri membri**: CPM, ultimate e risorse degli alleati dipendono da quanto il log registra sugli altri giocatori (non solo su quello locale). Va verificato in M0 su un log di gruppo.
- **Phonebox**: confermare a quale progetto si fa riferimento come modello di UI.
