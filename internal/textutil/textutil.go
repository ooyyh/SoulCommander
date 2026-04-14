package textutil

import "strings"

func NormalizeWhitespace(input string) string {
	return strings.Join(strings.Fields(input), " ")
}

func Shorten(input string, maxRunes int) string {
	if maxRunes < 1 {
		return ""
	}

	runes := []rune(strings.TrimSpace(input))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes-1]) + "…"
}
