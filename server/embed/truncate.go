package embed

import (
	"strings"
)

const (
	charsPerToken     = 4
	defaultTokenLimit = 8000
)

var tokenLimits = map[string]int{
	"text-embedding-3-small":        8000,
	"text-embedding-3-large":        8000,
	"text-embedding-ada-002":        8000,
	"embed-english-v3.0":            500,
	"embed-multilingual-v3.0":       500,
	"embed-english-light-v3.0":      500,
	"embed-multilingual-light-v3.0": 500,
	"embed-v4.0":                    128000,
	"voyage-4-large":                32000,
	"voyage-4":                      32000,
	"voyage-4-lite":                 32000,
	"voyage-3-large":                32000,
	"voyage-3.5":                    32000,
	"voyage-3.5-lite":               32000,
	"voyage-code-3":                 32000,
	"voyage-finance-2":              32000,
	"voyage-law-2":                  16000,
}

func charLimit(model string) int {
	tokens, ok := tokenLimits[model]
	if !ok {
		tokens = defaultTokenLimit
	}
	return tokens * charsPerToken
}

func Truncate(texts []string, model string) ([]string, int) {
	limit := charLimit(model)
	out := make([]string, len(texts))
	cut := 0
	for i, text := range texts {
		text = strings.ToValidUTF8(text, "\uFFFD")
		short := truncateText(text, limit)
		if len(short) != len(text) {
			cut++
		}
		out[i] = short
	}
	return out, cut
}

func truncateText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	count := 0
	for i := range text {
		if count == limit {
			return text[:i]
		}
		count++
	}
	return text
}
