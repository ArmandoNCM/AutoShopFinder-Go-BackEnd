package repository

import "strings"

// EscapeLikePattern escapes `%`, `_`, and `\` for use in LIKE with ESCAPE '\\' in MySQL.
func EscapeLikePattern(value string) string {
	var b strings.Builder
	b.Grow(len(value) + 4)
	for _, r := range value {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '%':
			b.WriteString(`\%`)
		case '_':
			b.WriteString(`\_`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
