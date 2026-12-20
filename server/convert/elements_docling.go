package convert

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strconv"
	"strings"
)

const imagePlaceholder = "<!-- image -->"

type doclingDocument struct {
	Body          doclingNode               `json:"body"`
	Groups        []doclingNode             `json:"groups"`
	Texts         []doclingNode             `json:"texts"`
	Tables        []doclingNode             `json:"tables"`
	Pictures      []doclingNode             `json:"pictures"`
	KeyValueItems []doclingNode             `json:"key_value_items"`
	FormItems     []doclingNode             `json:"form_items"`
	Pages         map[string]jsontext.Value `json:"pages"`
}

type doclingRef struct {
	Ref string `json:"$ref"`
}

type doclingNode struct {
	SelfRef      string        `json:"self_ref"`
	Children     []doclingRef  `json:"children"`
	ContentLayer string        `json:"content_layer"`
	Label        string        `json:"label"`
	Prov         []doclingProv `json:"prov"`
	Text         string        `json:"text"`
	Orig         string        `json:"orig"`
	Captions     []doclingRef  `json:"captions"`
	Data         *doclingTable `json:"data"`
}

type doclingProv struct {
	PageNo *int           `json:"page_no"`
	BBox   jsontext.Value `json:"bbox"`
}

type doclingTable struct {
	Grid [][]struct {
		Text string `json:"text"`
	} `json:"grid"`
}

func (d *doclingDocument) resolve(ref string) (*doclingNode, bool) {
	parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
	if len(parts) != 2 {
		return nil, false
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 0 {
		return nil, false
	}
	var list []doclingNode
	switch parts[0] {
	case "groups":
		list = d.Groups
	case "texts":
		list = d.Texts
	case "tables":
		list = d.Tables
	case "pictures":
		list = d.Pictures
	case "key_value_items":
		list = d.KeyValueItems
	case "form_items":
		list = d.FormItems
	default:
		return nil, false
	}
	if index >= len(list) {
		return nil, false
	}
	return &list[index], true
}

func (d *doclingDocument) items() []*doclingNode {
	var items []*doclingNode
	seen := map[string]bool{}
	var walk func(node *doclingNode, depth int)
	walk = func(node *doclingNode, depth int) {
		if depth > 64 {
			return
		}
		for _, child := range node.Children {
			if seen[child.Ref] {
				continue
			}
			seen[child.Ref] = true
			resolved, ok := d.resolve(child.Ref)
			if !ok {
				continue
			}
			isGroup := strings.HasPrefix(child.Ref, "#/groups/")
			if !isGroup && (resolved.ContentLayer == "" || resolved.ContentLayer == "body") {
				items = append(items, resolved)
			}
			if !strings.HasPrefix(child.Ref, "#/pictures/") {
				walk(resolved, depth+1)
			}
		}
	}
	walk(&d.Body, 0)
	return items
}

func (d *doclingDocument) captionText(node *doclingNode) string {
	var parts []string
	for _, ref := range node.Captions {
		if caption, ok := d.resolve(ref.Ref); ok {
			if text := stripText(caption.text()); text != "" {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, " ")
}

func (n *doclingNode) text() string {
	if n.Text != "" {
		return n.Text
	}
	return n.Orig
}

func doclingKind(label string) string {
	label = strings.ToLower(label)
	switch {
	case label == "title" || label == "section_header" || label == "heading":
		return "heading"
	case strings.Contains(label, "table"):
		return "table"
	case label == "picture" || label == "figure" || label == "image" || label == "chart":
		return "image"
	case strings.Contains(label, "formula") || strings.Contains(label, "equation"):
		return "equation"
	case label == "text":
		return "text"
	}
	return "unknown"
}

func doclingElements(document *doclingDocument, markdown, ext string) []Element {
	if document == nil {
		return textElements(markdown, ext)
	}
	full := []rune(markdown)
	var elements []Element
	cursor := 0
	for _, item := range document.items() {
		kind := doclingKind(item.Label)
		var text string
		var at located
		switch kind {
		case "table":
			text, at, cursor = locateTable(full, item, cursor)
		case "image":
			text = document.captionText(item)
			at, cursor = locateNeedle(full, []rune(imagePlaceholder), cursor)
		default:
			text = stripText(item.text())
			at, cursor = locateNeedle(full, []rune(text), cursor)
		}
		classified, classifiedCaption := classifyBlock(text)
		if (kind == "text" || kind == "unknown") && classified != "text" {
			kind = classified
		}
		if text == "" && kind != "image" && kind != "table" && kind != "equation" {
			continue
		}
		caption := document.captionText(item)
		if caption == "" && kind == "heading" {
			caption = text
		}
		if caption == "" {
			caption = classifiedCaption
		}
		element := newElement(kind, text, truncateRunes(caption, captionLimit), at, full,
			map[string]any{"source": "docling", "label": strings.ToLower(item.Label)})
		if len(item.Prov) > 0 {
			element.Page = item.Prov[0].PageNo
			if bbox := item.Prov[0].BBox; len(bbox) > 0 && (bbox.Kind() == '{' || bbox.Kind() == '[') {
				var value any
				if json.Unmarshal(bbox, &value) == nil {
					element.BBox = value
				}
			}
		}
		elements = append(elements, element)
	}
	if len(elements) == 0 {
		return textElements(markdown, ext)
	}
	if imageExtensions[ext] && !hasImage(elements) {
		elements = append([]Element{wholeImageElement(full)}, elements...)
	}
	return reindex(elements)
}

func hasImage(elements []Element) bool {
	for _, element := range elements {
		if element.Kind == "image" {
			return true
		}
	}
	return false
}

func locateNeedle(full, needle []rune, cursor int) (located, int) {
	needle = stripRunes(needle)
	if len(needle) == 0 {
		return located{}, cursor
	}
	at := indexRunes(full, needle, cursor)
	if at < 0 {
		at = indexRunes(full, needle, 0)
	}
	if at < 0 {
		return located{}, cursor
	}
	end := at + len(needle)
	return located{start: at, end: end, ok: true}, end
}
