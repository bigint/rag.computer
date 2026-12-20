package chunk

type Strategy string

const (
	Paragraph Strategy = "paragraph"
	Recursive Strategy = "recursive"
)

type Piece struct {
	Text      string
	CharStart int
	CharEnd   int
}

func Split(text string, strategy Strategy, size, overlap int) []Piece {
	runes := []rune(text)
	var spans []span
	if strategy == Recursive {
		spans = recursiveSpans(runes, size)
	} else {
		spans = paragraphSpans(runes, size)
	}
	spans = withoutBlank(spans)
	spans = applyOverlap(spans, overlap)
	pieces := make([]Piece, len(spans))
	for i, s := range spans {
		pieces[i] = Piece{Text: string(s.text), CharStart: s.start, CharEnd: s.end}
	}
	return pieces
}

type span struct {
	text  []rune
	start int
	end   int
}

func strippedSpan(segment []rune, start int) span {
	leading := leadingSpace(segment)
	stripped := strip(segment)
	return span{text: stripped, start: start + leading, end: start + leading + len(stripped)}
}

func flushSpan(current []rune, start int) (span, bool) {
	if isBlank(current) {
		return span{}, false
	}
	return strippedSpan(current, start), true
}

func withoutBlank(spans []span) []span {
	kept := spans[:0]
	for _, s := range spans {
		if len(s.text) > 0 {
			kept = append(kept, s)
		}
	}
	return kept
}

func applyOverlap(spans []span, overlap int) []span {
	if overlap <= 0 || len(spans) <= 1 {
		return spans
	}
	result := make([]span, 0, len(spans))
	result = append(result, spans[0])
	for i := 1; i < len(spans); i++ {
		previous := spans[i-1].text
		tail := previous[max(0, len(previous)-overlap):]
		originalTailLen := len(tail)
		if space := index(tail, []rune(" "), 0); space != -1 {
			tail = tail[space+1:]
		}
		merged := spans[i].text
		joiner := 0
		if len(tail) > 0 {
			merged = concat(tail, []rune(" "), spans[i].text)
			joiner = 1
		}
		result = append(result, span{
			text:  merged,
			start: max(0, spans[i].start-originalTailLen-joiner),
			end:   spans[i].end,
		})
	}
	return result
}
