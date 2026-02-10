package sanitize

import "strings"

func stripCRLF(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\r', '\n', '\t':
			return '_'
		default:
			return r
		}
	}, s)
}
