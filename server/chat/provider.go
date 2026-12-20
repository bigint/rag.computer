package chat

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const maxErrorBody = 64 << 10

type completionRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	Temperature    float64         `json:"temperature"`
	Stream         bool            `json:"stream,omitzero"`
	ResponseFormat *responseFormat `json:"response_format,omitzero"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type completionResponse struct {
	Choices []struct {
		Message struct {
			Content *string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type providerError struct {
	status  int
	message string
	auth    bool
}

func (e *providerError) Error() string {
	return e.message
}

type call struct {
	baseURL     string
	credential  Credential
	model       string
	messages    []Message
	temperature float64
	jsonObject  bool
}

func (t *Turn) call() call {
	return call{
		baseURL:     t.BaseURL,
		credential:  t.Credential,
		model:       t.Model,
		messages:    t.Messages,
		temperature: t.Temperature,
	}
}

func (s *Service) send(ctx context.Context, c call, stream bool, timeout time.Duration) (*http.Response, error) {
	base := c.baseURL
	if base == "" {
		base = defaultBaseURL
	}
	client, normalized, err := s.policy(ctx).Client(ctx, base, timeout)
	if err != nil {
		return nil, upstream(msgURLRejected)
	}
	body := completionRequest{Model: c.model, Messages: c.messages, Temperature: c.temperature, Stream: stream}
	if c.jsonObject {
		body.ResponseFormat = &responseFormat{Type: "json_object"}
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode the chat request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, normalized+"/chat/completions", bytes.NewReader(encoded))
	if err != nil {
		return nil, upstream(msgURLRejected)
	}
	req.Header.Set("Authorization", "Bearer "+c.credential.APIKey)
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &providerError{message: "Couldn't reach the chat provider: " + transportReason(err)}
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		return nil, readProviderError(resp)
	}
	return resp, nil
}

func (s *Service) complete(ctx context.Context, userID *uuid.UUID, c call) (string, error) {
	resp, err := s.send(ctx, c, false, modelTimeout)
	if err != nil {
		return "", s.providerFailure(ctx, userID, c.credential, err)
	}
	defer resp.Body.Close()
	var decoded completionResponse
	if err := json.UnmarshalRead(resp.Body, &decoded); err != nil {
		return "", s.providerFailure(ctx, userID, c.credential,
			&providerError{message: "The chat provider sent a response that couldn't be read."})
	}
	if len(decoded.Choices) == 0 {
		return "", errNoChoices
	}
	if content := decoded.Choices[0].Message.Content; content != nil {
		return *content, nil
	}
	return "", nil
}

var errNoChoices = errors.New("no choices")

func (s *Service) streamCompletion(ctx context.Context, userID *uuid.UUID, c call, yield func(string) error) error {
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var stalled atomic.Bool
	idle := time.AfterFunc(modelTimeout, func() {
		stalled.Store(true)
		cancel()
	})
	defer idle.Stop()
	resp, err := s.send(streamCtx, c, true, 0)
	if err == nil {
		defer resp.Body.Close()
		err = readStream(resp.Body, func() { idle.Reset(modelTimeout) }, yield)
	}
	var pe *providerError
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case stalled.Load():
		return s.providerFailure(ctx, userID, c.credential,
			&providerError{message: "The chat provider stopped responding for 60 seconds."})
	case errors.As(err, &pe):
		return s.providerFailure(ctx, userID, c.credential, err)
	case errors.Is(err, errStreamRead):
		return s.providerFailure(ctx, userID, c.credential,
			&providerError{message: "The chat provider's stream broke off."})
	}
	return err
}

func (s *Service) providerFailure(ctx context.Context, userID *uuid.UUID, credential Credential, err error) error {
	var pe *providerError
	if !errors.As(err, &pe) {
		return err
	}
	message := pe.message
	if pe.auth {
		if credential.Source == sourceSaved {
			message = msgSavedRejected
			s.clearSavedKey(ctx, userID)
		} else {
			message = fmt.Sprintf("OpenAI rejected the %s. Use a fresh key generated from the OpenAI API keys page.",
				credential.Source)
		}
	}
	slog.Warn("chat provider call failed", "status", pe.status, "source", string(credential.Source), "error", redact(pe.message))
	return upstream(message)
}

type errorEnvelope struct {
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func readProviderError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	return providerErrorFrom(resp.StatusCode, raw)
}

func providerErrorFrom(status int, raw []byte) *providerError {
	detail := ""
	code := ""
	var envelope errorEnvelope
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Error != nil {
		detail = strings.TrimSpace(envelope.Error.Message)
		if text, ok := envelope.Error.Code.(string); ok {
			code = text
		}
	}
	if detail == "" {
		detail = strings.TrimSpace(string(raw))
	}
	message := fmt.Sprintf("The chat provider answered with HTTP %d.", status)
	if status == 0 {
		message = "The chat provider reported an error."
	}
	if detail != "" {
		message = strings.TrimSuffix(message, ".") + ": " + detail
		if !strings.HasSuffix(message, ".") {
			message += "."
		}
	}
	lowered := strings.ToLower(detail + " " + code)
	return &providerError{
		status:  status,
		message: message,
		auth:    status == http.StatusUnauthorized || strings.Contains(lowered, "invalid_api_key") || strings.Contains(lowered, "incorrect api key"),
	}
}

func transportReason(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			break
		}
		err = next
	}
	text := err.Error()
	if !strings.HasSuffix(text, ".") {
		text += "."
	}
	return text
}
