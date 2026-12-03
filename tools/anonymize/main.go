// Comando anonymize: estrae frammenti piccoli da un Encounter.log reale
// (Log-Esempio/) e sostituisce nomi e @account con segnaposto stabili,
// per produrre file di test da salvare in testdata/.
package main

import (
	"fmt"
	"os"
)

func main() {
	// TODO(M0): leggere il log, selezionare un intervallo (es. un fight),
	// sostituire nomi/@account con "Giocatore N"/"@account N", scrivere in testdata/.
	fmt.Fprintln(os.Stderr, "anonymize: non ancora implementato")
	os.Exit(1)
}
