package convert

import (
	"archive/zip"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateUploadRejectsUnsupportedEmptyAndMismatchedFiles(t *testing.T) {
	cases := map[string]struct {
		filename string
		head     []byte
		size     int64
		valid    bool
	}{
		"a pdf with its magic bytes":       {"report.PDF", []byte("%PDF-1.7\n"), 10, true},
		"a pdf that is really a png":       {"report.pdf", []byte("\x89PNG\r\n\x1a\n"), 10, false},
		"an executable":                    {"setup.exe", []byte("MZ"), 10, false},
		"an empty text file":               {"notes.txt", nil, 0, false},
		"markdown has no magic to check":   {"notes.md", []byte("# hi"), 4, true},
		"a docx starting with a zip entry": {"memo.docx", []byte("PK\x03\x04rest"), 100, true},
	}
	for name, c := range cases {
		err := ValidateUpload(c.filename, c.head, c.size)
		var invalid *InvalidUploadError
		if c.valid && err != nil {
			t.Errorf("%s: got %v, want no error", name, err)
		}
		if !c.valid && !errors.As(err, &invalid) {
			t.Errorf("%s: got %v, want an InvalidUploadError", name, err)
		}
	}
}

func TestArchiveCheckNeedsContentTypesAndAStopsAtTheLimit(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, files map[string]string) string {
		path := filepath.Join(dir, name)
		out, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		archive := zip.NewWriter(out)
		for member, body := range files {
			w, _ := archive.Create(member)
			w.Write([]byte(body))
		}
		archive.Close()
		out.Close()
		return path
	}
	good := write("good.docx", map[string]string{"[Content_Types].xml": "<Types/>", "word/document.xml": "<w/>"})
	if err := checkArchive("good.docx", good, 1000); err != nil {
		t.Errorf("got %v for a well formed docx", err)
	}
	missing := write("missing.docx", map[string]string{"word/document.xml": "<w/>"})
	if err := checkArchive("missing.docx", missing, 1000); err == nil || !strings.Contains(err.Error(), "Content_Types") {
		t.Errorf("got %v, want a missing content types error", err)
	}
	bomb := write("bomb.xlsx", map[string]string{"[Content_Types].xml": "<Types/>", "xl/big.xml": strings.Repeat("0", 5000)})
	if err := checkArchive("bomb.xlsx", bomb, 1000); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("got %v, want a decompressed size error", err)
	}
	if err := checkArchive("plain.pdf", bomb, 1000); err != nil {
		t.Errorf("got %v, want non archives skipped", err)
	}
}

func TestClassifyBlockMatchesThePythonRules(t *testing.T) {
	cases := map[string]struct {
		block   string
		kind    string
		caption string
	}{
		"markdown image with alt text": {"See ![Revenue chart](chart.png) here", "image", "Revenue chart"},
		"heading strips hashes":        {"## Regional results", "heading", "Regional results"},
		"pipe table":                   {"| a | b |\n|---|---|\n| 1 | 2 |", "table", ""},
		"display math":                 {"$$\nx^2\n$$", "equation", ""},
		"inline equation line":         {"E = mc2", "equation", ""},
		"plain prose":                  {"The quarter closed strongly.", "text", ""},
	}
	for name, c := range cases {
		kind, caption := classifyBlock(c.block)
		if kind != c.kind || caption != c.caption {
			t.Errorf("%s: got %q %q, want %q %q", name, kind, caption, c.kind, c.caption)
		}
	}
}

func TestTextElementsCarryRuneOffsetsAndContext(t *testing.T) {
	text := "# Résumé\n\n\n  Première ligne ici.\n\n| a | b |\n| 1 | 2 |"
	elements := textElements(text, ".md")
	if len(elements) != 3 {
		t.Fatalf("got %d elements, want 3: %+v", len(elements), elements)
	}
	runes := []rune(text)
	want := []string{"heading", "text", "table"}
	for i, element := range elements {
		if element.Index != i || element.Kind != want[i] {
			t.Errorf("element %d: got index %d kind %q, want %q", i, element.Index, element.Kind, want[i])
		}
		if got := string(runes[element.CharStart:element.CharEnd]); got != element.Text {
			t.Errorf("element %d: offsets hold %q, text is %q", i, got, element.Text)
		}
		if element.Context != strings.TrimSpace(text) {
			t.Errorf("element %d: got context %q", i, element.Context)
		}
	}
}

func TestImageUploadsGetAWholeImageElementFirst(t *testing.T) {
	elements := textElements("Scanned words", ".png")
	if len(elements) != 2 || elements[0].Kind != "image" || elements[0].CharEnd != 13 || elements[1].Index != 1 {
		t.Errorf("got %+v, want an image element then the text", elements)
	}
}

const doclingSample = `{
  "body": {"self_ref": "#/body", "children": [{"$ref": "#/texts/0"}, {"$ref": "#/texts/1"}]},
  "texts": [
    {"self_ref": "#/texts/0", "content_layer": "furniture", "label": "title", "text": "Page title", "children": []},
    {"self_ref": "#/texts/1", "content_layer": "body", "label": "title", "text": "Quarterly report",
     "children": [{"$ref": "#/texts/2"}, {"$ref": "#/tables/0"}, {"$ref": "#/pictures/0"}]},
    {"self_ref": "#/texts/2", "content_layer": "body", "label": "text", "text": "Revenue rose.",
     "prov": [{"page_no": 2, "bbox": {"l": 1, "t": 2, "r": 3, "b": 4}}], "children": []},
    {"self_ref": "#/texts/3", "content_layer": "body", "label": "caption", "text": "Figure 1: Revenue.", "children": []}
  ],
  "tables": [
    {"self_ref": "#/tables/0", "content_layer": "body", "label": "table", "children": [], "captions": [],
     "data": {"grid": [[{"text": "Region"}, {"text": "Revenue"}], [{"text": "North"}, {"text": "120"}]]}}
  ],
  "pictures": [
    {"self_ref": "#/pictures/0", "content_layer": "body", "label": "picture",
     "children": [{"$ref": "#/texts/3"}], "captions": [{"$ref": "#/texts/3"}]}
  ],
  "pages": {"1": {}, "2": {}}
}`

func TestDoclingElementsFollowReadingOrderAndLocateInMarkdown(t *testing.T) {
	markdown := "# Quarterly report\n\nRevenue rose.\n\n| Region | Revenue |\n|--------|---------|\n| North  | 120     |\n\nFigure 1: Revenue.\n\n<!-- image -->"
	var document doclingDocument
	if err := json.Unmarshal([]byte(doclingSample), &document); err != nil {
		t.Fatal(err)
	}
	elements := doclingElements(&document, markdown, ".pdf")
	kinds := make([]string, len(elements))
	for i, element := range elements {
		kinds[i] = element.Kind
	}
	if strings.Join(kinds, ",") != "heading,text,table,image" {
		t.Fatalf("got kinds %v", kinds)
	}
	runes := []rune(markdown)
	heading, text, table, image := elements[0], elements[1], elements[2], elements[3]
	if heading.Caption != "Quarterly report" || string(runes[heading.CharStart:heading.CharEnd]) != "Quarterly report" {
		t.Errorf("got heading %+v", heading)
	}
	if text.Page == nil || *text.Page != 2 || text.BBox == nil {
		t.Errorf("got text provenance page=%v bbox=%v", text.Page, text.BBox)
	}
	if !table.Located || !strings.HasPrefix(table.Text, "| Region") || !strings.HasSuffix(table.Text, "| 120     |") {
		t.Errorf("got table %+v", table)
	}
	if image.Text != "Figure 1: Revenue." || image.Caption != "Figure 1: Revenue." || string(runes[image.CharStart:image.CharEnd]) != imagePlaceholder {
		t.Errorf("got image %+v", image)
	}
	if document.Pages == nil || len(document.Pages) != 2 {
		t.Errorf("got %d pages, want 2", len(document.Pages))
	}
}

func TestNativeTextRejectsInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.txt")
	os.WriteFile(path, []byte("ok \xff\xfe broken"), 0o600)
	_, err := readNative(path)
	if !IsPermanent(err) {
		t.Errorf("got %v, want a permanent error", err)
	}
}
