package api

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
)

func docParseFormMetadata(raw string) map[string]any {
	if raw == "" {
		return map[string]any{}
	}
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return map[string]any{}
	}
	object, ok := parsed.(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return object
}

func docMetadata(p *auth.Principal, c *catalog.Collection, metadata map[string]any) (map[string]any, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}
	if problem := docSchemaProblem(metadata, c.MetadataSchema); problem != "" {
		return nil, httpapi.ErrMessage(http.StatusBadRequest, "metadata: "+problem)
	}
	return tenantMetadata(p, docTenantField(c), metadata)
}

func docSchemaProblem(metadata map[string]any, schema map[string]any) string {
	if len(schema) == 0 {
		return ""
	}
	if kind, ok := schema["type"]; ok && kind != nil && kind != "" && kind != "object" {
		return "The top-level metadata schema must have type object."
	}
	if required, ok := schema["required"].([]any); ok {
		for _, key := range required {
			name, _ := key.(string)
			if _, present := metadata[name]; !present {
				return fmt.Sprintf("Metadata is missing the required field %q.", name)
			}
		}
	}
	properties, _ := schema["properties"].(map[string]any)
	for key, rawSpec := range properties {
		value, present := metadata[key]
		if !present {
			continue
		}
		spec, _ := rawSpec.(map[string]any)
		if problem := docPropertyProblem(key, value, spec); problem != "" {
			return problem
		}
	}
	return ""
}

func docPropertyProblem(key string, value any, spec map[string]any) string {
	if kind, ok := spec["type"].(string); ok && kind != "" {
		matches, known := docTypeMatches(kind, value)
		if !known {
			return fmt.Sprintf("Unknown schema type %q for field %q.", kind, key)
		}
		if !matches {
			return fmt.Sprintf("Metadata field %q must be %s.", key, kind)
		}
	}
	if options, ok := spec["enum"].([]any); ok && !slices.ContainsFunc(options, func(o any) bool { return docJSONEqual(o, value) }) {
		return fmt.Sprintf("Metadata field %q must be one of the allowed values.", key)
	}
	text, isText := value.(string)
	if pattern, ok := spec["pattern"].(string); ok && isText {
		re, err := regexp.Compile("^(?:" + pattern + ")$")
		if err != nil || !re.MatchString(text) {
			return fmt.Sprintf("Metadata field %q must match the pattern %q.", key, pattern)
		}
	}
	if limit, ok := spec["minLength"].(float64); ok && isText && float64(utf8.RuneCountInString(text)) < limit {
		return fmt.Sprintf("Metadata field %q must be at least %v characters.", key, limit)
	}
	if limit, ok := spec["maxLength"].(float64); ok && isText && float64(utf8.RuneCountInString(text)) > limit {
		return fmt.Sprintf("Metadata field %q must be at most %v characters.", key, limit)
	}
	number, isNumber := value.(float64)
	if limit, ok := spec["minimum"].(float64); ok && isNumber && number < limit {
		return fmt.Sprintf("Metadata field %q must be at least %v.", key, limit)
	}
	if limit, ok := spec["maximum"].(float64); ok && isNumber && number > limit {
		return fmt.Sprintf("Metadata field %q must be at most %v.", key, limit)
	}
	return ""
}

func docTypeMatches(kind string, value any) (bool, bool) {
	switch kind {
	case "string":
		_, ok := value.(string)
		return ok, true
	case "number":
		_, ok := value.(float64)
		return ok, true
	case "integer":
		n, ok := value.(float64)
		return ok && n == float64(int64(n)), true
	case "boolean":
		_, ok := value.(bool)
		return ok, true
	case "array":
		_, ok := value.([]any)
		return ok, true
	case "object":
		_, ok := value.(map[string]any)
		return ok, true
	}
	return false, false
}

func docJSONEqual(a, b any) bool {
	left, errA := json.Marshal(a, json.Deterministic(true))
	right, errB := json.Marshal(b, json.Deterministic(true))
	return errA == nil && errB == nil && string(left) == string(right)
}
