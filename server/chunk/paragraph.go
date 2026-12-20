package chunk

var (
	paragraphBreak = []rune("\n\n")
	lineBreak      = []rune("\n")
	sentenceBreak  = []rune(". ")
	sentenceLine   = []rune(".\n")
	space          = []rune(" ")
)

func paragraphSpans(text []rune, size int) []span {
	if isBlank(text) || size <= 0 {
		return nil
	}
	var spans []span
	cursor := 0
	var current []rune
	currentStart := 0
	for _, rawParagraph := range split(text, paragraphBreak) {
		paragraph := strip(rawParagraph)
		if len(paragraph) == 0 {
			continue
		}
		at := index(text, rawParagraph, cursor)
		if at < 0 {
			at = cursor
		}
		paragraphStart := at + leadingSpace(rawParagraph)
		cursor = at + len(rawParagraph)

		if len(current)+len(paragraph)+2 <= size {
			if len(current) > 0 {
				current = concat(current, paragraphBreak, paragraph)
			} else {
				current = paragraph
				currentStart = paragraphStart
			}
			continue
		}
		if flushed, ok := flushSpan(current, currentStart); ok {
			spans = append(spans, flushed)
		}
		current = nil
		if len(paragraph) > size {
			var parts []span
			parts, current, currentStart = splitOversizedParagraph(paragraph, paragraphStart, size)
			spans = append(spans, parts...)
		} else {
			current = paragraph
			currentStart = paragraphStart
		}
	}
	if final, ok := flushSpan(current, currentStart); ok {
		spans = append(spans, final)
	}
	return spans
}

func splitOversizedParagraph(paragraph []rune, paragraphStart, size int) ([]span, []rune, int) {
	var spans []span
	var carry []rune
	carryStart := 0
	cursor := paragraphStart
	for _, sentence := range split(replaceAll(paragraph, sentenceBreak, sentenceLine), lineBreak) {
		relative := index(paragraph, sentence, cursor-paragraphStart)
		sentenceStart := cursor
		if relative >= 0 {
			sentenceStart = paragraphStart + relative
		}
		cursor = sentenceStart + len(sentence)

		if len(carry)+len(sentence)+1 <= size {
			if len(carry) > 0 {
				carry = concat(carry, space, sentence)
			} else {
				carry = sentence
				carryStart = sentenceStart
			}
			continue
		}
		if flushed, ok := flushSpan(carry, carryStart); ok {
			spans = append(spans, flushed)
		}
		carry = nil
		if len(sentence) > size {
			var parts []span
			parts, carry, carryStart = splitOversizedSentence(sentence, sentenceStart, size)
			spans = append(spans, parts...)
		} else {
			carry = sentence
			carryStart = sentenceStart
		}
	}
	return spans, carry, carryStart
}

func splitOversizedSentence(sentence []rune, sentenceStart, size int) ([]span, []rune, int) {
	var spans []span
	var carry []rune
	carryStart := 0
	for at := 0; at < len(sentence); at += size {
		end := min(at+size, len(sentence))
		part := sentence[at:end]
		if at+size < len(sentence) {
			spans = append(spans, strippedSpan(part, sentenceStart+at))
		} else {
			carry = part
			carryStart = sentenceStart + at
		}
	}
	return spans, carry, carryStart
}
