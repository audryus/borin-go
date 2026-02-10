package sanitize

import "unicode/utf8"

const logMaxLen = 100

func LogValue(input string) string {
	if utf8.RuneCountInString(input) > logMaxLen {
		input = string([]rune(input)[:logMaxLen]) + "…"
	}

	return stripCRLF(input)
}
