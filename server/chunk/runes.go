package chunk

import "unicode"

func isSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

func leadingSpace(s []rune) int {
	n := 0
	for n < len(s) && isSpace(s[n]) {
		n++
	}
	return n
}

func strip(s []rune) []rune {
	start := leadingSpace(s)
	end := len(s)
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isBlank(s []rune) bool {
	return leadingSpace(s) == len(s)
}

func index(haystack, needle []rune, from int) int {
	if from < 0 {
		from = 0
	}
	if from > len(haystack) {
		return -1
	}
	last := len(haystack) - len(needle)
	for i := from; i <= last; i++ {
		if equalAt(haystack, needle, i) {
			return i
		}
	}
	return -1
}

func equalAt(haystack, needle []rune, at int) bool {
	for j, r := range needle {
		if haystack[at+j] != r {
			return false
		}
	}
	return true
}

func split(s, sep []rune) [][]rune {
	var parts [][]rune
	start := 0
	for {
		at := index(s, sep, start)
		if at < 0 {
			return append(parts, s[start:])
		}
		parts = append(parts, s[start:at])
		start = at + len(sep)
	}
}

func replaceAll(s, old, replacement []rune) []rune {
	parts := split(s, old)
	out := make([]rune, 0, len(s))
	for i, part := range parts {
		if i > 0 {
			out = append(out, replacement...)
		}
		out = append(out, part...)
	}
	return out
}

func concat(parts ...[]rune) []rune {
	total := 0
	for _, part := range parts {
		total += len(part)
	}
	out := make([]rune, 0, total)
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}
