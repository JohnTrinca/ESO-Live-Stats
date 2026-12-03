# Formato di Encounter.log

Documento della milestone M0. Ricavato da un log reale di Sunspire Veterano (gruppo da 12, ~1,5 milioni di righe, 268 MB, versione log `15`, client `eso.live.12.1`). I nomi negli esempi sono sostituiti da segnaposto. Frammenti anonimizzati dello stesso log sono in [`testdata/`](../testdata/README.md).

Legenda: ✅ verificato sul log · ⚠️ interpretazione probabile, da confermare.

---

## 1. Struttura generale

- Testo UTF-8, una riga per evento, **fine riga CRLF**. ✅
- L'ultima riga può essere **incompleta** (il gioco scrive a blocchi): il tailer deve tenerla in buffer. ✅
- Campi separati da virgole. Due eccezioni che impediscono uno split ingenuo: ✅
  - stringhe tra virgolette, che **possono contenere virgole** (es. `"Jesters Food: Max H, Reg MS"`);
  - array tra `[ ]`, anche annidati (`PLAYER_INFO`).
- Campo 0: tempo in **ms dall'inizio del log** (`BEGIN_LOG`). Campo 1: tipo di evento. ✅
- Booleani: `T` / `F`. Enumerazioni in maiuscolo (`DAMAGE`, `HOSTILE`, …). ✅
- Il numero di campi di uno stesso evento può variare (campi opzionali in coda): il parser deve accettare campi in più o in meno. ✅
- Gli `unitId` vengono **riusati**: un id rimosso con `UNIT_REMOVED` può essere riassegnato a un'altra unità con un nuovo `UNIT_ADDED`. La tabella va aggiornata a ogni `UNIT_ADDED`. ✅

Volume indicativo (trial completo): 74% `EFFECT_CHANGED`, 20% `COMBAT_EVENT`, 5% `BEGIN_CAST`/`END_CAST`, il resto è trascurabile.

---

## 2. Stato unità (blocco ricorrente)

Molti eventi contengono uno o due blocchi "stato unità" di **10 campi**:

| # | Campo | Esempio | Note |
|---|---|---|---|
| 0 | unitId | `47` | `0` = nessuna unità (blocco tutto a zero) |
| 1 | salute `cur/max` | `27276/27276` | |
| 2 | magicka `cur/max` | `15706/15706` | |
| 3 | stamina `cur/max` | `32025/32067` | |
| 4 | ultimate `cur/max` | `498/500` | ✅ presente anche per gli **altri membri del gruppo** |
| 5 | werewolf `cur/max` | `850/1000` | ⚠️ barra licantropo (sempre `x/1000`) |
| 6 | scudo | `11790` | valore assoluto dello scudo danni |
| 7 | x | `0.5186` | ✅ coordinata **normalizzata sulla mappa** corrente (0–1) |
| 8 | y | `0.2116` | ✅ |
| 9 | direzione | `5.6311` | ✅ radianti; a volte negativa |

Il blocco **bersaglio** può essere:
- 10 campi come sopra;
- `*` = bersaglio coincide con la sorgente;
- 10 campi a zero (`0,0/0,…,0.0000`) = nessun bersaglio.

I mostri hanno magicka/stamina/ultimate a `0/0`.

---

## 3. Eventi

### Sessione e contesto

| Evento | Campi dopo il tipo | Esempio |
|---|---|---|
| `BEGIN_LOG` | timestamp assoluto (ms epoch), versione log, server, lingua, versione client | `5,BEGIN_LOG,1795637658516,15,"EU Megaserver","en","eso.live.12.1"` |
| `END_LOG` | — | (assente nel log analizzato) |
| `ZONE_CHANGED` | zoneId, nome, difficoltà (`NONE`/`NORMAL`/`VETERAN`) | `224,ZONE_CHANGED,1121,"Sunspire",VETERAN` |
| `MAP_CHANGED` | mapId, nome, percorso texture | `578,MAP_CHANGED,1650,"Sunspire Temple Vestibule","elsweyr/SunSpireHall001_base"` |
| `TRIAL_INIT` | trialId, in corso, completato, inizio ms, durata ms, successo, punteggio ⚠️ | `225,TRIAL_INIT,12,F,F,0,0,F,0` |
| `BEGIN_TRIAL` | trialId, timestamp assoluto | `191838,BEGIN_TRIAL,12,1795637850500` |
| `END_TRIAL` | trialId, durata ms, successo, punteggio, bonus vitalità ⚠️ | `1560815,END_TRIAL,12,1369000,T,250604,33000` |
| `BEGIN_COMBAT` / `END_COMBAT` | — (riguardano solo il giocatore locale) | `207138,BEGIN_COMBAT` |

### Unità

`UNIT_ADDED` — 16 campi dopo il tipo: ✅

| # | Campo | Esempio giocatore | Esempio pet |
|---|---|---|---|
| 2 | unitId | `1` | `75` |
| 3 | tipo (`PLAYER`/`MONSTER`/`OBJECT`) | `PLAYER` | `MONSTER` |
| 4 | giocatore locale | `T` | `F` |
| 5 | indice nel gruppo (1–12, 0 = nessuno) | `1` | `0` |
| 6 | monsterId | `0` | `32351` |
| 7 | **boss** | `F` | `F` |
| 8 | classId | `2` | `0` |
| 9 | raceId | `5` | `0` |
| 10 | nome | `"Nome Personaggio"` | `"Ball of Lightning"` |
| 11 | @account | `"@account"` | `""` |
| 12 | characterId (64 bit, stabile) | `6663759632373917100` | `0` |
| 13 | livello | `50` | `50` |
| 14 | punti campione | `2290` | `160` |
| 15 | **unità proprietaria** | `0` | `1` |
| 16 | reazione (`PLAYER_ALLY`/`NPC_ALLY`/`HOSTILE`/`NEUTRAL`/`FRIENDLY`) | `PLAYER_ALLY` | `NPC_ALLY` |
| 17 | nel gruppo del giocatore locale | `T` | `F` |

`UNIT_CHANGED` — unitId, classId, raceId, nome, @account, characterId, livello, punti campione, proprietario, reazione, nel gruppo. ✅
`UNIT_REMOVED` — unitId. ✅

### Abilità ed effetti

| Evento | Campi | Esempio |
|---|---|---|
| `ABILITY_INFO` | abilityId, nome, icona, interrompibile ⚠️, bloccabile ⚠️ | `5538,ABILITY_INFO,16499,"Light Attack (Dual Wield)","/esoui/art/icons/…dds",T,T` |
| `EFFECT_INFO` | abilityId, tipo (`BUFF`/`DEBUFF`), status effect (`NONE`/`MAGIC`/`BLEED`/`ROOT`/`SNARE`…), visualizzazione (`DEFAULT`/`NEVER`), [abilityId sinergia concessa] | `189273,EFFECT_INFO,268123,BUFF,NONE,NEVER,252368` |
| `PLAYER_INFO` | unitId, [abilityId passivi/buff], [stack], [[equipaggiamento]], [barra principale], [barra secondaria] | ogni slot: `[HEAD,187614,T,16,ARMOR_STURDY,LEGENDARY,651,…]` |

`PLAYER_INFO` è emesso per **tutti i membri del gruppo** all'inizio di ogni combattimento. ✅

### Combattimento

`COMBAT_EVENT` ✅

| # | Campo | Esempio |
|---|---|---|
| 2 | risultato | `DAMAGE` |
| 3 | tipo danno | `FIRE` |
| 4 | tipo risorsa (powerType) | `1` |
| 5 | valore | `2049` |
| 6 | overflow (overkill / overheal) | `0` |
| 7 | castTrackId | `24103058` |
| 8 | abilityId | `42056` |
| 9–18 | stato unità **sorgente** | |
| 19… | stato unità **bersaglio** (o `*`) | |

Risultati osservati, per uso:

| Uso | Risultati |
|---|---|
| Danno | `DAMAGE`, `CRITICAL_DAMAGE`, `DOT_TICK`, `DOT_TICK_CRITICAL`, `BLOCKED_DAMAGE`, `DAMAGE_SHIELDED`, `FALL_DAMAGE` |
| Cura | `HEAL`, `CRITICAL_HEAL`, `HOT_TICK`, `HOT_TICK_CRITICAL`, `HEAL_ABSORBED` |
| Risorse | `POWER_ENERGIZE`, `POWER_DRAIN` |
| Morte | `DIED`, `DIED_XP`, `KILLING_BLOW` (non osservato), `REINCARNATING`, `SOUL_GEM_RESURRECTION_ACCEPTED` |
| Controllo | `STUNNED`, `SNARED`, `ROOTED`, `KNOCKBACK`, `STAGGERED`, `FEARED`, `OFFBALANCE`, `TAUNTED`, `INTERRUPT` |
| Mitigazione | `IMMUNE`, `DODGED`, `REFLECTED`, `INTERCEPTED` |
| Ignorabili | `QUEUED`, `ABILITY_ON_COOLDOWN`, `BAD_TARGET`, `CASTER_DEAD`, `TARGET_DEAD`, `CANNOT_USE`, `INSUFFICIENT_RESOURCE`, `FAILED`, `BUSY`, `SPRINTING`, `FALLING`, `IN_AIR`, … |

Note:
- `DIED`/`DIED_XP`: la **sorgente** è chi ha dato il colpo finale, il **bersaglio** è chi muore (salute `0/max`); abilityId = abilità del colpo finale.
- `HEAL`: il campo overflow contiene l'**overheal**.
- `DAMAGE_SHIELDED`: danno assorbito da uno scudo del **bersaglio**. Non dice chi ha lanciato lo scudo (vedi §4).

`BEGIN_CAST` — durata ms, canalizzato, castTrackId, abilityId, stato sorgente, stato bersaglio. ✅
`END_CAST` — esito (`COMPLETED`/`PLAYER_CANCELLED`/`INTERRUPTED`), castTrackId, abilityId, [abilityId e unitId di chi ha interrotto]. ✅

`EFFECT_CHANGED` — tipo (`GAINED`/`UPDATED`/`FADED`), stack, castTrackId, abilityId, stato **sorgente**, stato **bersaglio**, [castTrackId di rimozione]. ✅
`HEALTH_REGEN` — rigenerazione effettiva, stato unità. ✅

---

## 4. Esito dei punti [DA VERIFICARE] dell'analisi

| Punto | Esito |
|---|---|
| Formato generale (tempo, tipo, virgolette, array) | ✅ confermato; le stringhe contengono virgole |
| Campo **owner** in `UNIT_ADDED` (pet → proprietario) | ✅ campo 15; es. `Ball of Lightning` → unità 1 |
| Flag **boss** | ✅ campo 7 di `UNIT_ADDED` |
| Posizione x/y normalizzata e direzione | ✅ in ogni stato unità, per tutte le unità → minimappa/radar fattibile |
| **Ultimate** degli altri membri | ✅ campo 4 dello stato unità (`cur/500`) |
| Magicka/stamina degli altri membri | ✅ |
| **Cast** degli altri membri (CPM) | ✅ `BEGIN_CAST` per tutti i 12 membri |
| Attacchi leggeri | ✅ compaiono come `BEGIN_CAST` con abilità `Light Attack (…)`; gli attacchi pesanti come `Heavy Attack (…)` |
| Elenco risultati di danno | ✅ vedi §3 |
| Scudi assegnati per healer | ⚠️ `DAMAGE_SHIELDED` indica solo il bersaglio protetto; per attribuirlo a chi ha lanciato lo scudo serve incrociare gli `EFFECT_CHANGED` dello scudo attivo sul bersaglio |
| Morti e colpo finale | ✅ `DIED` / `DIED_XP` |
| Debuff sul boss | ✅ `EFFECT_CHANGED` con sorgente = giocatore, bersaglio = boss; `EFFECT_INFO` dice se è un DEBUFF |
| `BEGIN_COMBAT`/`END_COMBAT` | ✅ senza campi, solo per il giocatore locale |
| Nomi nascosti | Nessun giocatore con nome vuoto in questo log: comportamento ancora da osservare |
| Ritardo di scrittura | Non misurabile dal file: da misurare in gioco (M3) |

---

## 5. Conseguenze per il parser

- Tokenizer a stati (virgolette + profondità `[ ]`), non `strings.Split`.
- Accettare CRLF e LF; ignorare la riga finale incompleta.
- Tabelle di unità, abilità ed effetti azzerate a ogni `BEGIN_LOG` e aggiornate (non solo inserite) a ogni `UNIT_ADDED`.
- Stato bersaglio: gestire i tre casi (blocco completo, `*`, blocco a zero).
- Campi in coda opzionali: leggere per posizione e tollerare lunghezze diverse.

---

## 6. Validazione con ESO Logs

Fight di riferimento: primo Lokkestiiz Veterano HM (4:34) dello stesso log, confrontato con il report di ESO Logs.

| Metrica | Esito |
|---|---|
| Durata del fight | identica (4:34.1) |
| Danno e DPS per giocatore | scarto massimo **0,02%** su tutti i 12 giocatori (tolleranza M2: ±2%) |
| Quote % | identiche al decimale |
| Cure | inferiori a ESO Logs: la differenza totale (~3,2 M) coincide con il danno assorbito dagli scudi (`DAMAGE_SHIELDED` sui membri del gruppo, 3,16 M). ESO Logs conta gli scudi come cure e li attribuisce a chi li ha lanciati |

Regole confermate dal confronto:
- risultati di danno: `DAMAGE`, `CRITICAL_DAMAGE`, `DOT_TICK`, `DOT_TICK_CRITICAL`, `BLOCKED_DAMAGE`, `DAMAGE_SHIELDED` (scudi dei nemici);
- il danno dei pet va al proprietario (campo owner);
- si conta solo il danno verso unità `HOSTILE`;
- durata = dal primo all'ultimo danno del gruppo.

### Scudi

Il log non dice chi ha lanciato lo scudo che assorbe un danno. Lo si ricava così (`internal/fights/shields.go`):
- quando un `EFFECT_CHANGED` (`GAINED`/`UPDATED`) fa salire il valore dello scudo del bersaglio, quell.effetto è uno scudo di chi l.ha lanciato, con capacità pari all.aumento;
- `FADED` lo rimuove;
- ogni `DAMAGE_SHIELDED` consuma per primo lo scudo applicato per ultimo (LIFO).

Sul fight di riferimento, cure + scudi per giocatore rispetto a ESO Logs: healer e tank entro il 5% (Galatea 1,195 M contro 1,20 M; Ritaunta 534k contro 529k; Alastaray 2,81 M contro 2,93 M), DPS entro il 15% su valori piccoli. Le strategie FIFO e proporzionale danno risultati peggiori.

### Morti

- `DIED` e `DIED_XP` sullo stesso giocatore entro 1 s sono la stessa morte.
- Il colpo finale (`DAMAGE` con overkill nel campo overflow) è scritto **dopo** `DIED`, con lo stesso tempo.
- Morte di riferimento: Galatea a 3:33, Glacial Fist del Frost Atronach, come in ESO Logs.

### Ultimate

- Il valore `cur/500` arriva per tutti i 12 membri del gruppo, in ogni `COMBAT_EVENT`, `EFFECT_CHANGED` e `BEGIN_CAST` in cui compaiono come sorgente o bersaglio: fuori dal combattimento può restare fermo a lungo (il frame lo segnala come dato vecchio dopo 60 s).
- Un calo di almeno 50 punti indica un'ultimate usata; il nome viene dal `BEGIN_CAST` dello stesso giocatore entro 1,5 s.

### Debuff sul boss

- Si contano gli `EFFECT_CHANGED` con `EFFECT_INFO` di tipo `DEBUFF`, bersaglio ostile e sorgente un giocatore (o un suo pet). Più abilityId con lo stesso nome (es. quattro varianti di Minor Breach) sono lo stesso debuff: è attivo finché almeno un'istanza (abilità + sorgente) è attiva.
- La copertura si misura sul bersaglio principale (il boss ingaggiato con più vita massima), dall'ingaggio alla morte o all'ultimo danno del fight.
- Il set di Alkosh compare come **Line-Breaker** (insieme a Roar of Alkosh), Z'en come **Touch of Z'en**.
- ESO Logs, con il filtro "tutti i nemici", dà coperture più alte (es. Major Breach 70% contro il 57% sul solo Lokkestiiz) perché conta anche gli add durante le fasi in volo; il confronto sul solo boss non è stato possibile dall'interfaccia web.

### Danno subito

- Conta il danno dei nemici (sorgente ostile, anche tramite pet) sui membri del gruppo, **overkill compreso**: così i totali per giocatore coincidono con ESO Logs (Lokkestiiz, primo kill: 7.513.129 contro 7,51m; Galatea 666.805 contro 666,8k).
- Negli eventi `DAMAGE_SHIELDED` l'abilityId è quello dello **scudo** che assorbe (es. 40237 Reviving Barrier), non dell'attacco: nel dettaglio per abilità quel danno è raggruppato come «Assorbito dagli scudi».

### Buff di gruppo

- Si seguono solo i buff Major/Minor e pochi altri (Empower, Powerful Assault, Aggressive Horn), per nome: i giocatori hanno decine di effetti permanenti che non interessano.
- Copertura per giocatore dall'inizio alla fine del fight; i buff già attivi all'apertura del fight contano dall'inizio. La media è sui membri presenti nel fight.
- Non ancora confrontati con ESO Logs.

### CPM

- `BEGIN_CAST` è registrato per **tutti** i membri del gruppo e comprende attacchi leggeri e pesanti («Light Attack (…)», «Heavy Attack (…)»), cambio arma, bash, schivate, break free, pozioni («Restore Magicka», «Restore Health»…) e sinergie.
- I `BEGIN_CAST` degli attacchi leggeri sono sempre almeno quanti i colpi a segno (gli altri sono mancati o fuori combattimento): sono la fonte completa.
- CPM = (skill + attacchi leggeri) al minuto sulla durata del fight; weaving = attacchi leggeri per skill. Non contano sinergie, pozioni, schivate, bash, cambio arma e attacchi pesanti. I cast dei 3 s prima del primo danno contano nel fight.
- Su Lokkestiiz (primo kill) i CPM vanno da 22 a 63.

### Sinergie e resurrezioni

- Le sinergie si riconoscono dall'ultimo campo di `EFFECT_INFO` (abilityId della sinergia concessa): 19 nel log di esempio (Healing Combustion, Feeding Frenzy, Purify, Radiate, Grave Robber, Runebreak, Conduit…).
- Una resurrezione è il cast «Resurrect» completato (`END_CAST COMPLETED` con lo stesso castTrackId), seguito da `COMBAT_EVENT SOUL_GEM_RESURRECTION_ACCEPTED` (sorgente = chi resuscita, bersaglio = chi è morto) quando chi è morto accetta, anche 10–15 s dopo: entro 30 s sono la stessa resurrezione.

### Timer e fasi

- Per il boss principale si registra il momento in cui la vita scende sotto ogni soglia del 10%; la stima del tempo alla morte è lineare (vita tolta dall'ingaggio diviso il tempo trascorso). Lokkestiiz, primo kill: 90% a 0:11, 50% a 1:45, 10% a 4:27; le pause tra 80→70% e 50→40% sono le fasi in volo.
