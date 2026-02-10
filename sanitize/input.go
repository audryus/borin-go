package sanitize

import (
	"strings"
	"unicode/utf8"
)

const uuidLen = 36

func UUID(s string) string {
	return LimitInput(s, uuidLen)
}

func LimitInput(s string, maxLen int) string {
	str := strings.TrimSpace(strings.Clone(s))
	if str == "" {
		return str
	}

	if maxLen > -1 {
		if utf8.RuneCountInString(str) > maxLen {
			str = string([]rune(str)[:maxLen])
		}
	}

	return stripCRLF(str)
}

func Input(s string) string {
	str := strings.TrimSpace(strings.Clone(s))
	if str == "" {
		return str
	}

	return stripCRLF(str)
}
