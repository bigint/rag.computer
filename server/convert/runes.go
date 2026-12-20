package convert

import (
	"strings"
	"unicode"
)

func isSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

func stripRunes(s []rune) []rune {
	start := 0
	for start < len(s) && isSpace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func leadingSpaces(s []rune) int {
	n := 0
	for n < len(s) && isSpace(s[n]) {
		n++
	}
	return n
}

func stripText(s string) string {
	return strings.TrimFunc(s, isSpace)
}

func indexRunes(haystack, needle []rune, from int) int {
	from = max(from, 0)
	if from > len(haystack) {
		return -1
	}
	for i := from; i <= len(haystack)-len(needle); i++ {
		matched := true
		for j, r := range needle {
			if haystack[i+j] != r {
				matched = false
				break
			}
		}
		if matched {
			return i
		}
	}
	return -1
}

func splitRunes(s, sep []rune) [][]rune {
	var parts [][]rune
	start := 0
	for {
		at := indexRunes(s, sep, start)
		if at < 0 {
			return append(parts, s[start:])
		}
		parts = append(parts, s[start:at])
		start = at + len(sep)
	}
}

func truncateRunes(s string, limit int) string {
	count := 0
	for i := range s {
		if count == limit {
			return s[:i]
		}
		count++
	}
	return s
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.FieldsFunc(s, func(r rune) bool {
		switch r {
		case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			return true
		}
		return false
	})
}
