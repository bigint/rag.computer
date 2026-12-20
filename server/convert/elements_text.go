package convert

import (
	"regexp"
	"strings"
	"unicode"
)

const (
	ElementTextLimit = 8000
	ContextRadius    = 600
	captionLimit     = 1000
)

var imageExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".gif": true, ".bmp": true, ".tif": true, ".tiff": true,
}

var validKinds = map[string]bool{"text": true, "heading": true, "table": true, "image": true, "equation": true, "unknown": true}

var (
	markdownImage = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	mathBlock     = regexp.MustCompile(`^\s*(\$\$|\\\[|\\begin\{equation\})`)
)

var equationMarkers = []string{"=", `\frac`, `\sum`, `\int`, `\le`, `\ge`, "^", "_"}

func validKind(kind string) string {
	if validKinds[kind] {
		return kind
	}
	return "unknown"
}

type located struct {
	start, end int
	ok         bool
}

func newElement(kind, text, caption string, at located, full []rune, metadata map[string]any) Element {
	element := Element{
		Kind:     validKind(kind),
		Text:     truncateRunes(text, ElementTextLimit),
		Caption:  caption,
		Metadata: metadata,
	}
	if at.ok {
		element.Located = true
		element.CharStart = at.start
		element.CharEnd = at.end
		element.Context = surroundingContext(full, at.start, at.end)
	}
	return element
}

func surroundingContext(full []rune, start, end int) string {
	left := max(0, start-ContextRadius)
	right := min(len(full), end+ContextRadius)
	if left >= right {
		return ""
	}
	return string(stripRunes(full[left:right]))
}

func wholeImageElement(full []rune) Element {
	element := Element{
		Kind:     "image",
		Text:     truncateRunes(string(full), ElementTextLimit),
		Metadata: map[string]any{"source": "upload"},
	}
	if len(full) > 0 {
		element.Located = true
		element.CharEnd = len(full)
		element.Context = string(full[:min(len(full), ContextRadius*2)])
	}
	return element
}

func textElements(text, ext string) []Element {
	full := []rune(text)
	var elements []Element
	if imageExtensions[ext] {
		elements = append(elements, wholeImageElement(full))
	}
	cursor := 0
	for _, rawBlock := range splitRunes(full, []rune("\n\n")) {
		block := stripRunes(rawBlock)
		if len(block) == 0 {
			cursor += len(rawBlock) + 2
			continue
		}
		start := indexRunes(full, rawBlock, cursor)
		if start < 0 {
			start = cursor
		}
		charStart := start + leadingSpaces(rawBlock)
		kind, caption := classifyBlock(string(block))
		elements = append(elements, newElement(kind, string(block), caption,
			located{start: charStart, end: charStart + len(block), ok: true}, full,
			map[string]any{"source": "text"}))
		cursor = start + len(rawBlock) + 2
	}
	if len(elements) == 0 {
		if stripped := stripRunes(full); len(stripped) > 0 {
			start := indexRunes(full, stripped, 0)
			element := newElement("text", string(stripped), "", located{start: start, end: start + len(stripped), ok: true}, full,
				map[string]any{"source": "text"})
			element.Context = string(full[:min(len(full), ContextRadius*2)])
			elements = append(elements, element)
		}
	}
	return reindex(elements)
}

func reindex(elements []Element) []Element {
	for i := range elements {
		elements[i].Index = i
	}
	return elements
}

func classifyBlock(block string) (string, string) {
	if match := markdownImage.FindStringSubmatch(block); match != nil {
		return "image", stripText(match[1])
	}
	if strings.HasPrefix(block, "#") {
		return "heading", truncateRunes(stripText(strings.TrimLeft(block, "#")), captionLimit)
	}
	var lines []string
	for _, line := range splitLines(block) {
		if line = stripText(line); line != "" {
			lines = append(lines, line)
		}
	}
	for i := 0; i+1 < len(lines); i++ {
		if strings.Count(lines[i], "|") >= 2 && strings.Count(lines[i+1], "|") >= 2 {
			return "table", ""
		}
	}
	if mathBlock.MatchString(block) || looksLikeEquation(block) {
		return "equation", ""
	}
	for _, line := range lines {
		if looksLikeEquation(line) {
			return "equation", ""
		}
	}
	return "text", ""
}

func looksLikeEquation(block string) bool {
	compact := stripText(block)
	if len([]rune(compact)) > 500 || strings.Contains(compact, "\n") {
		return false
	}
	hasMarker := false
	for _, marker := range equationMarkers {
		if strings.Contains(compact, marker) {
			hasMarker = true
			break
		}
	}
	return hasMarker && strings.ContainsFunc(compact, unicode.IsLetter)
}
