package mcp

import (
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
)

const (
	collectionPattern = `^[a-zA-Z][a-zA-Z0-9_]*$`
	uuidPattern       = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
)

type property struct {
	name   string
	schema *jsonschema.Schema
}

func object(required []string, props ...property) *jsonschema.Schema {
	properties := make(map[string]*jsonschema.Schema, len(props))
	order := make([]string, 0, len(props))
	for _, p := range props {
		properties[p.name] = p.schema
		order = append(order, p.name)
	}
	if required == nil {
		required = []string{}
	}
	return &jsonschema.Schema{
		Type:          "object",
		Properties:    properties,
		PropertyOrder: order,
		Required:      required,
	}
}

func collectionName(name string) property {
	return property{name, &jsonschema.Schema{
		Type:        "string",
		Description: "Collection name",
		MinLength:   jsonschema.Ptr(1),
		MaxLength:   jsonschema.Ptr(128),
		Pattern:     collectionPattern,
	}}
}

func documentID() property {
	return property{"document_id", &jsonschema.Schema{
		Type:        "string",
		Description: "Document UUID",
		Pattern:     uuidPattern,
	}}
}

func integer(name, description string, minimum, maximum, fallback int) property {
	s := &jsonschema.Schema{
		Type:        "integer",
		Description: description,
		Minimum:     jsonschema.Ptr(float64(minimum)),
		Default:     []byte(strconv.Itoa(fallback)),
	}
	if maximum > 0 {
		s.Maximum = jsonschema.Ptr(float64(maximum))
	}
	return property{name, s}
}

func limit(description string, maximum int) property {
	return integer("limit", description, 1, maximum, 50)
}

func offset() property {
	return integer("offset", "", 0, 0, 0)
}

func queryText() property {
	return property{"query", &jsonschema.Schema{
		Type:        "string",
		Description: "Natural-language query",
		MinLength:   jsonschema.Ptr(1),
	}}
}

func boolean(name, description string) property {
	return property{name, &jsonschema.Schema{
		Type:        "boolean",
		Description: description,
		Default:     []byte("false"),
	}}
}

func nullable(name, kind, description string) property {
	return property{name, &jsonschema.Schema{
		Types:       []string{kind, "null"},
		Description: description,
		Default:     []byte("null"),
	}}
}

func searchMode() property {
	return property{"search_mode", &jsonschema.Schema{
		Type:    "string",
		Enum:    []any{"semantic", "keyword", "hybrid"},
		Default: []byte(`"semantic"`),
	}}
}

func documentStatus() property {
	return property{"status", &jsonschema.Schema{
		Types:   []string{"string", "null"},
		Enum:    []any{"pending", "processing", "ready", "failed", nil},
		Default: []byte("null"),
	}}
}

func collectionList() property {
	return property{"collections", &jsonschema.Schema{
		Type:        "array",
		Description: "Collections to search in parallel",
		Items:       collectionName("").schema,
		MinItems:    jsonschema.Ptr(1),
		MaxItems:    jsonschema.Ptr(20),
	}}
}

func searchOptions(scoreHint, rerankHint, filterHint string) []property {
	return []property{
		integer("top_k", "", 1, 100, 10),
		searchMode(),
		nullable("min_score", "number", scoreHint),
		boolean("rerank", rerankHint),
		boolean("skip_cache", "Bypass the query caches"),
		nullable("filters", "object", filterHint),
	}
}
