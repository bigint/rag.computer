package chat

import (
	"strconv"
	"strings"

	"github.com/bigint/rag.computer/server/model"
)

const DefaultSystemPrompt = "You are bigRAG's grounded chat assistant. Answer using only the retrieved context. " +
	"If the context does not contain the answer, say you do not know. Cite every factual " +
	"claim with bracketed source numbers like [1] or [2]. Keep answers concise unless the " +
	"user asks for detail."

const (
	noChunksText         = "(no matching chunks were found)"
	maxContextChars      = 200_000
	minContextChars      = 100
	contextSlack         = 16
	metadataContextChars = 1600
	maxContextElements   = 5
	elementDetailChars   = 600
	sourceSeparator      = "\n\n---\n\n"
)

func modelMessages(systemPrompt, collection string, sources []model.ChatSource, userMessage string,
	contextChars int, multimodal bool) []Message {
	block := contextBlock(sources, contextChars, multimodal)
	combined := systemPrompt + "\n\nRetrieved context from collection \"" + collection + "\":\n\n" + block
	return []Message{
		{Role: string(model.ChatRoleSystem), Content: combined},
		{Role: string(model.ChatRoleUser), Content: userMessage},
	}
}

func contextBlock(sources []model.ChatSource, contextChars int, includeElements bool) string {
	if len(sources) == 0 {
		return noChunksText
	}
	remaining := max(minContextChars, min(contextChars, maxContextChars))
	var parts []string
	for i, source := range sources {
		prefix := "[" + strconv.Itoa(i+1) + "]" + sourceLabel(source) + " "
		metadataText := metadataContext(source)
		elementText := ""
		if includeElements {
			elementText = elementContext(source)
		}
		overhead := runeCount(prefix) + runeCount(metadataText) + runeCount(elementText)
		budget := remaining - overhead - contextSlack
		if budget <= 0 {
			break
		}
		text := truncateRunes(source.Text, budget)
		parts = append(parts, prefix+text+metadataText+elementText)
		remaining -= overhead + runeCount(text)
	}
	return strings.Join(parts, sourceSeparator)
}

func sourceLabel(source model.ChatSource) string {
	var parts []string
	if source.DocumentID != nil && *source.DocumentID != "" {
		parts = append(parts, "document_id "+*source.DocumentID)
	}
	if source.DocumentFilename != nil && *source.DocumentFilename != "" {
		parts = append(parts, "filename "+*source.DocumentFilename)
	}
	if source.ChunkIndex != nil {
		parts = append(parts, "chunk "+strconv.Itoa(*source.ChunkIndex))
	}
	if source.PageNo != nil {
		parts = append(parts, "page "+strconv.Itoa(*source.PageNo))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func metadataContext(source model.ChatSource) string {
	if source.Metadata == nil {
		return ""
	}
	raw, present := source.Metadata["document_metadata"]
	if (!present || raw == nil) && source.ChunkIndex == nil {
		raw = source.Metadata
	}
	metadata, ok := raw.(map[string]any)
	if !ok || len(metadata) == 0 {
		return ""
	}
	return "\nDocument metadata: " + truncateRunes(pythonJSON(metadata), metadataContextChars)
}

func elementContext(source model.ChatSource) string {
	if len(source.MultimodalElements) == 0 {
		return ""
	}
	var lines []string
	for _, element := range source.MultimodalElements[:min(len(source.MultimodalElements), maxContextElements)] {
		detail := firstNonEmpty(element.Summary, element.Caption, &element.Text)
		if detail != "" {
			lines = append(lines, "- "+element.Kind+": "+truncateRunes(detail, elementDetailChars))
		} else {
			lines = append(lines, "- "+element.Kind)
		}
	}
	return "\n\nRetrieved elements:\n" + strings.Join(lines, "\n")
}

func firstNonEmpty(values ...*string) string {
	for _, value := range values {
		if value != nil && *value != "" {
			return *value
		}
	}
	return ""
}

func runeCount(s string) int {
	return len([]rune(s))
}

func truncateRunes(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == limit {
			return s[:i]
		}
		count++
	}
	return s
}
