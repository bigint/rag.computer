package webhooks

import (
	"regexp"
	"unicode/utf8"
)

const maxMessage = 500

var (
	secretPattern     = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{8,}|sk-[A-Za-z0-9_-]{8,}|AIza[0-9A-Za-z_-]{20,}|whsec_[A-Za-z0-9_-]{8,}`)
	contextualPattern = regexp.MustCompile(`(?i)(api[_-]?key|authorization|bearer|secret|token)(["'\s:=]+)([A-Za-z0-9_\-/+]{16,})`)
)

func Sanitize(text string) string {
	cleaned := secretPattern.ReplaceAllString(text, "[REDACTED]")
	cleaned = contextualPattern.ReplaceAllString(cleaned, "${1}${2}[REDACTED]")
	if len(cleaned) <= maxMessage {
		return cleaned
	}
	cut := maxMessage
	for cut > 0 && !utf8.RuneStart(cleaned[cut]) {
		cut--
	}
	return cleaned[:cut]
}
