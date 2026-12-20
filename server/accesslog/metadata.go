package accesslog

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxMetadataDepth = 4
	maxMetadataItems = 32
	maxMetadataText  = 300
	maxMetadataKey   = 80
	redacted         = "[REDACTED]"
	truncated        = "[truncated]"
)

var sensitiveKeys = map[string]bool{
	"api_key":       true,
	"authorization": true,
	"cookie":        true,
	"password":      true,
	"prompt":        true,
	"query":         true,
	"secret":        true,
	"session":       true,
	"token":         true,
}

func safeMetadata(value any, depth int) any {
	if depth >= maxMetadataDepth {
		return truncated
	}
	switch v := value.(type) {
	case nil, bool, int, int32, int64, float32:
		return v
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}
		return v
	case string:
		return safeText(v)
	case map[string]any:
		out := map[string]any{}
		for i, key := range slices.Sorted(maps.Keys(v)) {
			if i >= maxMetadataItems {
				out["_truncated"] = true
				break
			}
			name := clip(key, maxMetadataKey)
			if sensitiveKeys[strings.ToLower(name)] {
				out[name] = redacted
				continue
			}
			out[name] = safeMetadata(v[key], depth+1)
		}
		return out
	case []any:
		return safeList(v, depth)
	case []string:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = item
		}
		return safeList(items, depth)
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() == reflect.Slice || reflected.Kind() == reflect.Array {
		items := make([]any, reflected.Len())
		for i := range items {
			items[i] = reflected.Index(i).Interface()
		}
		return safeList(items, depth)
	}
	if reflected.CanInt() || reflected.CanUint() || reflected.CanFloat() {
		return value
	}
	return clip(fmt.Sprint(value), maxMetadataText)
}

func safeList(items []any, depth int) []any {
	out := make([]any, 0, min(len(items), maxMetadataItems)+1)
	for _, item := range items[:min(len(items), maxMetadataItems)] {
		out = append(out, safeMetadata(item, depth+1))
	}
	if len(items) > maxMetadataItems {
		out = append(out, truncated)
	}
	return out
}

func safeText(text string) string {
	if strings.Contains(text, "://") {
		return safeURL(text)
	}
	if utf8.RuneCountInString(text) <= maxMetadataText {
		return text
	}
	return clip(text, maxMetadataText) + "..."
}

func safeURL(text string) string {
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return clip(text, maxMetadataText)
	}
	if parsed.User != nil {
		parsed.User = url.User(redacted)
	}
	if parsed.RawQuery != "" {
		query := parsed.Query()
		for key := range query {
			query[key] = []string{redacted}
		}
		parsed.RawQuery = query.Encode()
	}
	if parsed.Fragment != "" {
		parsed.Fragment = redacted
	}
	return clip(parsed.String(), maxMetadataText)
}

func encodeMetadata(value any) string {
	body, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		return "{}"
	}
	return string(body)
}

func clip(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return string([]rune(text)[:limit])
}

func roundTo(value float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(value*scale) / scale
}
