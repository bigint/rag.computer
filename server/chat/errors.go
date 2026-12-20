package chat

import (
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
)

const (
	maxErrorChars    = 500
	msgChatFailed    = "Chat request failed."
	upstreamCode     = "upstream_error"
	msgURLRejected   = "Chat provider URL was rejected by SSRF protection."
	msgSavedRejected = "OpenAI rejected the saved chat key. It has been cleared; save a fresh key generated from the OpenAI API keys page."
)

var (
	secretPattern           = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{8,}|sk-[A-Za-z0-9_-]{8,}|AIza[0-9A-Za-z_-]{20,}`)
	contextualSecretPattern = regexp.MustCompile(`(?i)(api[_-]?key|authorization|bearer)(["'\s:=]+)([A-Za-z0-9_\-]{40,})`)
)

func redact(text string) string {
	text = secretPattern.ReplaceAllString(text, "[REDACTED]")
	text = contextualSecretPattern.ReplaceAllString(text, "${1}${2}[REDACTED]")
	runes := []rune(text)
	if len(runes) > maxErrorChars {
		return string(runes[:maxErrorChars])
	}
	return text
}

func upstream(message string) *httpapi.Error {
	return httpapi.ErrCode(http.StatusBadGateway, upstreamCode, redact(message))
}

func invalid(message string) *httpapi.Error {
	return httpapi.ErrMessage(http.StatusBadRequest, message)
}

func PublicMessage(err error) string {
	var (
		e      *httpapi.Error
		fields form.FieldErrors
	)
	switch {
	case errors.As(err, &e):
		if e.Err != nil || e.Message == "" {
			return msgChatFailed
		}
		return redact(e.Message)
	case errors.As(err, &fields):
		var parts []string
		for _, field := range slices.Sorted(maps.Keys(fields)) {
			for _, message := range fields[field] {
				parts = append(parts, field+": "+message)
			}
		}
		return redact(strings.Join(parts, " "))
	}
	return msgChatFailed
}
