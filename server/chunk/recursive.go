package chunk

var recursiveSeparators = [][]rune{[]rune("\n\n"), []rune("\n"), []rune(". "), []rune(" "), {}}

func recursiveSpans(text []rune, size int) []span {
	if isBlank(text) || size <= 0 {
		return nil
	}
	return recursiveSplit(text, 0, recursiveSeparators, size)
}

func recursiveSplit(s []rune, offset int, separators [][]rune, size int) []span {
	if len(s) <= size || len(separators) == 0 {
		if isBlank(s) {
			return nil
		}
		return []span{strippedSpan(s, offset)}
	}
	separator, rest := separators[0], separators[1:]
	if len(separator) == 0 {
		var spans []span
		for at := 0; at < len(s); at += size {
			part := s[at:min(at+size, len(s))]
			if !isBlank(part) {
				spans = append(spans, strippedSpan(part, offset+at))
			}
		}
		return spans
	}
	var spans []span
	var current []rune
	currentStart := offset
	cursor := offset
	parts := split(s, separator)
	for i, part := range parts {
		piece := part
		if i < len(parts)-1 {
			piece = concat(part, separator)
		}
		if len(current)+len(piece) <= size {
			if len(current) == 0 {
				currentStart = cursor
			}
			current = concat(current, piece)
		} else {
			if len(current) > 0 {
				spans = append(spans, recursiveSplit(current, currentStart, rest, size)...)
			}
			current = piece
			currentStart = cursor
		}
		cursor += len(piece)
	}
	if len(current) > 0 {
		spans = append(spans, recursiveSplit(current, currentStart, rest, size)...)
	}
	return spans
}
