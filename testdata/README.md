# testdata

Frammenti di `Encounter.log` reali, **anonimizzati** con `tools/anonymize`: nomi, @account e characterId dei giocatori sono sostituiti da `Giocatore N`, `@giocatoreN` e `N`. Ogni file si legge da solo: inizia con `BEGIN_LOG` e contiene le unità e le abilità che servono. Le righe sono in CRLF, come quelle scritte dal gioco.

Origine: Sunspire Veterano, gruppo da 12, log versione `15`, client `eso.live.12.1`.

| File | Contenuto | Comando |
|---|---|---|
| `trash-sunspire.log` | primo combattimento trash (~15 s) | `-fight 1` |
| `lokkestiiz-inizio.log` | primi ~20 s del boss Lokkestiiz | `-from 406372 -to 428000` |
| `lokkestiiz-morte-giocatore.log` | morte di un membro del gruppo (`DIED` a 621663 ms) | `-from 612000 -to 626000` |
| `lokkestiiz-fine.log` | ultimi ~16 s del boss, con la sua morte (`DIED_XP` a 682527 ms) | `-from 674000 -to 690305` |

Per rigenerarli:

```
go run ./tools/anonymize -in Log-Esempio/25-12.log.txt <comando> -out testdata/<file>
```

Non aggiungere mai log non anonimizzati: i log originali restano in `Log-Esempio/`, che è in `.gitignore`.
