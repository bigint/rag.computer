package chunk

import (
	"strings"
	"testing"

	"github.com/bigint/rag.computer/server/convert"
)

func TestSplitMatchesThePythonChunker(t *testing.T) {
	cases := map[string]struct {
		text     string
		strategy Strategy
		size     int
		overlap  int
		want     []Piece
	}{
		"paragraphs pack until the size and skip blank runs": {
			text:     "Alpha beta gamma.\n\nDelta epsilon zeta eta.\n\n\n  Theta iota kappa lambda mu.\n\nNu xi.",
			strategy: Paragraph,
			size:     40,
			overlap:  0,
			want: []Piece{
				{Text: "Alpha beta gamma.", CharStart: 0, CharEnd: 17},
				{Text: "Delta epsilon zeta eta.", CharStart: 19, CharEnd: 42},
				{Text: "Theta iota kappa lambda mu.\n\nNu xi.", CharStart: 47, CharEnd: 82},
			},
		},
		"paragraph overlap trims the tail to a word boundary": {
			text:     "Alpha beta gamma.\n\nDelta epsilon zeta eta.\n\n\n  Theta iota kappa lambda mu.\n\nNu xi.",
			strategy: Paragraph,
			size:     40,
			overlap:  10,
			want: []Piece{
				{Text: "Alpha beta gamma.", CharStart: 0, CharEnd: 17},
				{Text: "gamma. Delta epsilon zeta eta.", CharStart: 8, CharEnd: 42},
				{Text: "zeta eta. Theta iota kappa lambda mu.\n\nNu xi.", CharStart: 36, CharEnd: 82},
			},
		},
		"oversized accented paragraph splits by sentence then by width": {
			text:     "Première phrase très longue avec des accents. Deuxième phrase ici. Troisième phrase qui dépasse largement la taille autorisée pour un morceau unique sans espace possible.",
			strategy: Paragraph,
			size:     30,
			overlap:  8,
			want: []Piece{
				{Text: "Première phrase très longue av", CharStart: 0, CharEnd: 30},
				{Text: "av ec des accents.", CharStart: 21, CharEnd: 45},
				{Text: "accents. Deuxième phrase ici.", CharStart: 37, CharEnd: 66},
				{Text: "ici. Troisième phrase qui dépasse l", CharStart: 58, CharEnd: 97},
				{Text: "l argement la taille autorisée p", CharStart: 88, CharEnd: 127},
				{Text: "p our un morceau unique sans esp", CharStart: 118, CharEnd: 157},
				{Text: "esp ace possible.", CharStart: 148, CharEnd: 170},
			},
		},
		"oversized single word splits into fixed width runes": {
			text:     "ééééééééééééééééééééééééééééééééééééééééééééééééé",
			strategy: Paragraph,
			size:     12,
			overlap:  0,
			want: []Piece{
				{Text: "éééééééééééé", CharStart: 0, CharEnd: 12},
				{Text: "éééééééééééé", CharStart: 12, CharEnd: 24},
				{Text: "éééééééééééé", CharStart: 24, CharEnd: 36},
				{Text: "éééééééééééé", CharStart: 36, CharEnd: 48},
				{Text: "é", CharStart: 48, CharEnd: 49},
			},
		},
		"recursive splitting walks the separator ladder": {
			text:     "# Title\n\nLine one\nLine two is longer\nLine three. Sentence two. Sentence three\n\n日本語のテキストです。これは二番目の文です。\n\nfinal words here",
			strategy: Recursive,
			size:     25,
			overlap:  0,
			want: []Piece{
				{Text: "# Title", CharStart: 0, CharEnd: 7},
				{Text: "Line one", CharStart: 9, CharEnd: 17},
				{Text: "Line two is longer", CharStart: 18, CharEnd: 36},
				{Text: "Line three.", CharStart: 37, CharEnd: 48},
				{Text: "Sentence two.", CharStart: 49, CharEnd: 62},
				{Text: "Sentence three", CharStart: 63, CharEnd: 77},
				{Text: "日本語のテキストです。これは二番目の文です。", CharStart: 79, CharEnd: 101},
				{Text: "final words here", CharStart: 103, CharEnd: 119},
			},
		},
		"recursive overlap counts runes in non latin text": {
			text:     "# Title\n\nLine one\nLine two is longer\nLine three. Sentence two. Sentence three\n\n日本語のテキストです。これは二番目の文です。\n\nfinal words here",
			strategy: Recursive,
			size:     25,
			overlap:  6,
			want: []Piece{
				{Text: "# Title", CharStart: 0, CharEnd: 7},
				{Text: "Title Line one", CharStart: 2, CharEnd: 17},
				{Text: "one Line two is longer", CharStart: 11, CharEnd: 36},
				{Text: "longer Line three.", CharStart: 30, CharEnd: 48},
				{Text: "three. Sentence two.", CharStart: 42, CharEnd: 62},
				{Text: "two. Sentence three", CharStart: 56, CharEnd: 77},
				{Text: "three 日本語のテキストです。これは二番目の文です。", CharStart: 72, CharEnd: 101},
				{Text: "目の文です。 final words here", CharStart: 96, CharEnd: 119},
			},
		},
		"blank text yields no pieces": {
			text:     "   \n\n  ",
			strategy: Paragraph,
			size:     10,
			overlap:  2,
			want:     []Piece{},
		},
		"short text is one piece": {
			text:     "short",
			strategy: Recursive,
			size:     100,
			overlap:  20,
			want: []Piece{
				{Text: "short", CharStart: 0, CharEnd: 5},
			},
		},
	}
	for name, c := range cases {
		got := Split(c.text, c.strategy, c.size, c.overlap)
		if len(got) != len(c.want) {
			t.Errorf("%s: got %d pieces %+v, want %d", name, len(got), got, len(c.want))
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: piece %d got %+v, want %+v", name, i, got[i], c.want[i])
			}
		}
	}
}

func TestOffsetsPointAtThePieceTextWithoutOverlap(t *testing.T) {
	text := "Première ligne.\n\nSeconde ligne avec ünïcödé.\n\n日本語の段落です。"
	runes := []rune(text)
	for _, strategy := range []Strategy{Paragraph, Recursive} {
		for _, piece := range Split(text, strategy, 20, 0) {
			if got := string(runes[piece.CharStart:piece.CharEnd]); got != piece.Text {
				t.Errorf("%s: offsets [%d,%d) hold %q, piece is %q", strategy, piece.CharStart, piece.CharEnd, got, piece.Text)
			}
		}
	}
}

func TestElementRefsSkipTextAndCapAtEight(t *testing.T) {
	elements := []convert.Element{{Index: 0, Kind: "text", Located: true, CharStart: 0, CharEnd: 10}}
	for i := 1; i <= 10; i++ {
		elements = append(elements, convert.Element{Index: i, Kind: "table", Located: true, CharStart: i, CharEnd: i + 5})
	}
	refs := ElementRefs(elements, "doc", 0, 20, 3)
	if len(refs) != MaxElementRefs {
		t.Fatalf("got %d refs, want %d", len(refs), MaxElementRefs)
	}
	if refs[0].ElementIndex != 1 || refs[0].Kind != "table" {
		t.Errorf("got first ref %+v, want the first table", refs[0])
	}
}

func TestUnlocatedElementsAttachToTheFirstChunkOnly(t *testing.T) {
	elements := []convert.Element{{Index: 0, Kind: "image", Text: strings.Repeat("x", 2000)}}
	if refs := ElementRefs(elements, "doc", 500, 900, 2); len(refs) != 0 {
		t.Errorf("got %d refs on a later chunk, want none", len(refs))
	}
	refs := ElementRefs(elements, "doc", 500, 900, 0)
	if len(refs) != 1 || len([]rune(refs[0].Text)) != ElementRefLimit {
		t.Errorf("got %+v, want one ref with text capped at %d", refs, ElementRefLimit)
	}
}

func TestPieceMetadataListsSortedContentKinds(t *testing.T) {
	elements := []convert.Element{
		{Index: 0, Kind: "table", Located: true, CharStart: 2, CharEnd: 8},
		{Index: 1, Kind: "image", Located: true, CharStart: 9, CharEnd: 12},
		{Index: 2, Kind: "equation", Located: true, CharStart: 40, CharEnd: 50},
	}
	pieces := []Piece{{Text: "a", CharStart: 0, CharEnd: 20}, {Text: "b", CharStart: 60, CharEnd: 70}}
	metadata := PieceMetadata(pieces, 0, "doc", elements)
	kinds, _ := metadata[0]["content_kinds"].([]string)
	if strings.Join(kinds, ",") != "image,table" {
		t.Errorf("got kinds %v, want image,table", kinds)
	}
	if _, ok := metadata[1]["multimodal_elements"]; ok {
		t.Errorf("got element refs on a piece with no overlap: %v", metadata[1])
	}
	if metadata[1]["char_start"] != 60 || metadata[1]["char_end"] != 70 {
		t.Errorf("got offsets %v, want 60 and 70", metadata[1])
	}
}
