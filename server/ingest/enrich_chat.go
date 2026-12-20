package ingest

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	maxSummaryChars   = 4000
	promptTextChars   = 8000
	promptContextLen  = 2000
	chatResponseLimit = 4 << 20
)

type chatError struct {
	status int
}

func (e *chatError) Error() string {
	return fmt.Sprintf("The chat provider answered with status %d.", e.status)
}

type chatContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type chatMessage struct {
	Role    string        `json:"role"`
	Content []chatContent `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatReply struct {
	Choices []struct {
		Message struct {
			Content *string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func summarize(ctx context.Context, client *http.Client, root, apiKey, model string, temperature float64,
	prompt string) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model:       model,
		Messages:    []chatMessage{{Role: "user", Content: []chatContent{{Type: "text", Text: prompt}}}},
		Temperature: temperature,
	})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(root, "/")+"/chat/completions",
		bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, chatResponseLimit))
	if err != nil {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", &chatError{status: response.StatusCode}
	}
	var reply chatReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		return "", fmt.Errorf("decode chat reply: %w", err)
	}
	if len(reply.Choices) == 0 || reply.Choices[0].Message.Content == nil {
		return "", nil
	}
	return *reply.Choices[0].Message.Content, nil
}

func enrichmentPrompt(e element) string {
	parts := []string{
		"Summarize this retrieved document element for grounded retrieval.",
		"Element kind: " + e.kind,
	}
	if e.caption != nil && *e.caption != "" {
		parts = append(parts, "Caption: "+*e.caption)
	}
	if e.text != "" {
		parts = append(parts, "Extracted text:\n"+truncateRunes(e.text, promptTextChars))
	}
	if e.context != nil && *e.context != "" {
		parts = append(parts, "Nearby context:\n"+truncateRunes(*e.context, promptContextLen))
	}
	return strings.Join(parts, "\n\n")
}
