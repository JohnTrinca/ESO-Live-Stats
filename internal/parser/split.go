package parser

// SplitFields divide una riga del log nei campi di primo livello.
// Le virgole dentro le virgolette o dentro gli array [ ] (anche annidati)
// non separano i campi. I campi sono restituiti così come sono, virgolette
// e parentesi comprese.
func SplitFields(line string) []string {
	fields := make([]string, 0, 32)
	depth := 0
	inQuote := false
	start := 0
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '"':
			inQuote = !inQuote
		case inQuote:
			// dentro una stringa: nessun separatore
		case c == '[':
			depth++
		case c == ']':
			if depth > 0 {
				depth--
			}
		case c == ',' && depth == 0:
			fields = append(fields, line[start:i])
			start = i + 1
		}
	}
	return append(fields, line[start:])
}

// Unquote toglie le virgolette esterne da un campo stringa, se presenti.
func Unquote(field string) string {
	if len(field) >= 2 && field[0] == '"' && field[len(field)-1] == '"' {
		return field[1 : len(field)-1]
	}
	return field
}
