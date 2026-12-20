package vectors

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/httpapi"
)

const MaxFilterConditions = 32

var fieldPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

var placeholderPattern = regexp.MustCompile(`\$(\d+)`)

type Filter struct {
	SQL  string
	Args []any
}

func (f *Filter) clause(offset int) (string, []any) {
	if f == nil || f.SQL == "" {
		return "TRUE", nil
	}
	if offset == 0 {
		return f.SQL, f.Args
	}
	shifted := placeholderPattern.ReplaceAllStringFunc(f.SQL, func(match string) string {
		n, _ := strconv.Atoi(match[1:])
		return "$" + strconv.Itoa(n+offset)
	})
	return shifted, f.Args
}

func invalidFilter(format string, args ...any) error {
	return httpapi.ErrMessage(http.StatusBadRequest, "That filter is invalid: "+fmt.Sprintf(format, args...)+".")
}

type filterBuilder struct {
	parts []string
	args  []any
}

func (b *filterBuilder) arg(v any) string {
	b.args = append(b.args, v)
	return "$" + strconv.Itoa(len(b.args))
}

func ParseFilter(raw map[string]any) (*Filter, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var b filterBuilder
	count := 0
	for _, field := range slices.Sorted(maps.Keys(raw)) {
		if !fieldPattern.MatchString(field) {
			return nil, invalidFilter("the field name %q isn't allowed", field)
		}
		value := raw[field]
		if isScalar(value) {
			count++
			b.parts = append(b.parts, b.condition(field, "$eq", value))
			continue
		}
		operators, ok := value.(map[string]any)
		if !ok {
			return nil, invalidFilter("the field %q needs a value or an operator object", field)
		}
		if len(operators) == 0 {
			return nil, invalidFilter("the field %q has no operators", field)
		}
		for _, op := range slices.Sorted(maps.Keys(operators)) {
			operand := operators[op]
			switch op {
			case "$eq", "$ne":
				if !isScalar(operand) {
					return nil, invalidFilter("%s needs a string, number or boolean", op)
				}
			case "$gt", "$gte", "$lt", "$lte":
				if _, ok := number(operand); !ok {
					return nil, invalidFilter("%s needs a number", op)
				}
			case "$in":
				list, ok := operand.([]any)
				if !ok {
					return nil, invalidFilter("$in needs a list")
				}
				for _, item := range list {
					if !isScalar(item) {
						return nil, invalidFilter("$in needs a list of strings, numbers or booleans")
					}
				}
			default:
				return nil, invalidFilter("the operator %q isn't supported for the field %q", op, field)
			}
			count++
			b.parts = append(b.parts, b.condition(field, op, operand))
		}
	}
	if count > MaxFilterConditions {
		return nil, invalidFilter("it has %d conditions and the limit is %d", count, MaxFilterConditions)
	}
	return &Filter{SQL: strings.Join(b.parts, " AND "), Args: b.args}, nil
}

func isScalar(v any) bool {
	switch v.(type) {
	case string, bool:
		return true
	}
	_, ok := number(v)
	return ok
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	}
	return 0, false
}

func comparison(op string) string {
	switch op {
	case "$gt":
		return ">"
	case "$gte":
		return ">="
	case "$lt":
		return "<"
	case "$lte":
		return "<="
	case "$ne":
		return "<>"
	}
	return "="
}

func (b *filterBuilder) condition(field, op string, value any) string {
	switch field {
	case "id":
		return b.idCondition(op, value)
	case "document_id":
		return b.documentCondition(op, value)
	case "chunk_index":
		return b.chunkIndexCondition(op, value)
	}
	return b.metadataCondition(field, op, value)
}

func never(op string) string {
	if op == "$ne" {
		return "TRUE"
	}
	return "FALSE"
}

func (b *filterBuilder) idCondition(op string, value any) string {
	switch op {
	case "$eq", "$ne":
		text, ok := value.(string)
		if !ok {
			return never(op)
		}
		return "id " + comparison(op) + " " + b.arg(text) + "::text"
	case "$in":
		var texts []string
		for _, item := range value.([]any) {
			if text, ok := item.(string); ok {
				texts = append(texts, text)
			}
		}
		if len(texts) == 0 {
			return "FALSE"
		}
		return "id = ANY(" + b.arg(texts) + "::text[])"
	}
	return "FALSE"
}

func (b *filterBuilder) documentCondition(op string, value any) string {
	switch op {
	case "$eq", "$ne":
		text, ok := value.(string)
		if !ok {
			return never(op)
		}
		if text == "" {
			if op == "$ne" {
				return "document_id IS NOT NULL"
			}
			return "document_id IS NULL"
		}
		id, err := uuid.Parse(text)
		if err != nil {
			return never(op)
		}
		if op == "$ne" {
			return "document_id IS DISTINCT FROM " + b.arg(id) + "::uuid"
		}
		return "document_id = " + b.arg(id) + "::uuid"
	case "$in":
		var (
			ids       []uuid.UUID
			allowNull bool
		)
		for _, item := range value.([]any) {
			text, ok := item.(string)
			if !ok {
				continue
			}
			if text == "" {
				allowNull = true
				continue
			}
			if id, err := uuid.Parse(text); err == nil {
				ids = append(ids, id)
			}
		}
		var parts []string
		if len(ids) > 0 {
			parts = append(parts, "document_id = ANY("+b.arg(ids)+"::uuid[])")
		}
		if allowNull {
			parts = append(parts, "document_id IS NULL")
		}
		if len(parts) == 0 {
			return "FALSE"
		}
		return "(" + strings.Join(parts, " OR ") + ")"
	}
	return "FALSE"
}

func (b *filterBuilder) chunkIndexCondition(op string, value any) string {
	if op == "$in" {
		var numbers []float64
		for _, item := range value.([]any) {
			if n, ok := number(item); ok {
				numbers = append(numbers, n)
			}
		}
		if len(numbers) == 0 {
			return "FALSE"
		}
		return "chunk_index = ANY(" + b.arg(numbers) + "::float8[])"
	}
	n, ok := number(value)
	if !ok {
		return never(op)
	}
	return "chunk_index " + comparison(op) + " " + b.arg(n) + "::float8"
}

func (b *filterBuilder) metadataCondition(field, op string, value any) string {
	switch op {
	case "$eq":
		return "metadata @> " + b.arg(map[string]any{field: value}) + "::jsonb"
	case "$ne":
		return "NOT (metadata @> " + b.arg(map[string]any{field: value}) + "::jsonb)"
	case "$in":
		list := value.([]any)
		if len(list) == 0 {
			return "FALSE"
		}
		documents := make([]map[string]any, len(list))
		for i, item := range list {
			documents[i] = map[string]any{field: item}
		}
		return "metadata @> ANY(" + b.arg(documents) + "::jsonb[])"
	}
	n, _ := number(value)
	key := b.arg(field)
	return "CASE WHEN jsonb_typeof(metadata -> " + key + "::text) = 'number' THEN (metadata ->> " + key +
		"::text)::float8 " + comparison(op) + " " + b.arg(n) + "::float8 ELSE FALSE END"
}
