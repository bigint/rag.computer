package settings

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func coerce(spec *Spec, raw jsontext.Value) (any, string) {
	trimmed := strings.TrimSpace(string(raw))
	isNull := trimmed == "" || trimmed == "null"
	switch spec.Kind {
	case KindBool:
		if isNull {
			return spec.Default, ""
		}
		var value bool
		if json.Unmarshal(raw, &value) == nil {
			return value, ""
		}
		var text string
		if json.Unmarshal(raw, &text) == nil {
			switch strings.ToLower(strings.TrimSpace(text)) {
			case "true":
				return true, ""
			case "false":
				return false, ""
			}
		}
		return nil, "must be true or false"
	case KindInt:
		number, ok, problem := readNumber(raw, isNull)
		if problem != "" {
			return nil, "must be a whole number"
		}
		if !ok {
			return spec.Default, ""
		}
		if number != math.Trunc(number) || math.Abs(number) > 1<<53 {
			return nil, "must be a whole number"
		}
		if problem := inRange(spec, number); problem != "" {
			return nil, problem
		}
		return int(number), ""
	case KindFloat:
		number, ok, problem := readNumber(raw, isNull)
		if problem != "" {
			return nil, "must be a number"
		}
		if !ok {
			return spec.Default, ""
		}
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, "must be a number"
		}
		if problem := inRange(spec, number); problem != "" {
			return nil, problem
		}
		return number, ""
	case KindSelect:
		if isNull {
			return spec.Default, ""
		}
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return nil, oneOf(spec.Options)
		}
		text = strings.TrimSpace(text)
		if !slices.Contains(spec.Options, text) {
			return nil, oneOf(spec.Options)
		}
		return text, ""
	case KindString:
		if isNull {
			return nil, ""
		}
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return nil, "must be text"
		}
		text = strings.TrimSpace(text)
		if text == "" {
			return nil, ""
		}
		return text, ""
	case KindSecret:
		if isNull {
			return "", ""
		}
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return nil, "must be text"
		}
		return strings.TrimSpace(text), ""
	case KindStringList:
		if isNull {
			return []string{}, ""
		}
		var items []string
		if json.Unmarshal(raw, &items) != nil {
			var text string
			if json.Unmarshal(raw, &text) != nil {
				return nil, "must be a list of text"
			}
			items = strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' })
		}
		out := []string{}
		for _, item := range items {
			if item = strings.TrimSpace(item); item != "" {
				out = append(out, item)
			}
		}
		return out, ""
	case KindIntList:
		if isNull {
			return slices.Clone(spec.Default.([]int)), ""
		}
		var numbers []float64
		if json.Unmarshal(raw, &numbers) != nil {
			return nil, "must be a list of whole numbers"
		}
		out := make([]int, 0, len(numbers))
		for _, number := range numbers {
			if number != math.Trunc(number) || number < 0 || number > 1<<31 {
				return nil, "must be a list of whole numbers of zero or more"
			}
			out = append(out, int(number))
		}
		return out, ""
	}
	return nil, "isn't a setting"
}

func readNumber(raw jsontext.Value, isNull bool) (float64, bool, string) {
	if isNull {
		return 0, false, ""
	}
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		return number, true, ""
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return 0, false, "bad"
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, false, ""
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, false, "bad"
	}
	return parsed, true, ""
}

func inRange(spec *Spec, number float64) string {
	if spec.Min != nil && number < *spec.Min {
		return "must be at least " + formatBound(*spec.Min)
	}
	if spec.Max != nil && number > *spec.Max {
		return "must be at most " + formatBound(*spec.Max)
	}
	return ""
}

func formatBound(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func oneOf(options []string) string {
	return fmt.Sprintf("must be one of: %s", strings.Join(options, ", "))
}

func encode(value any) []byte {
	if value == nil {
		return []byte("null")
	}
	body, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		panic(err)
	}
	return body
}
