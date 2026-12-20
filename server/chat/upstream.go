package chat

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxStreamLine = 1 << 20

var errStreamRead = errors.New("read the chat stream")

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content *string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func readStream(body io.Reader, onLine func(), yield func(string) error) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64<<10), maxStreamLine)
	var data []string
	dispatch := func() (bool, error) {
		if len(data) == 0 {
			return false, nil
		}
		payload := strings.Join(data, "\n")
		data = data[:0]
		return handlePayload(payload, yield)
	}
	for scanner.Scan() {
		if onLine != nil {
			onLine()
		}
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			done, err := dispatch()
			if err != nil || done {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value, _ := strings.Cut(line, ":")
		if field != "data" {
			continue
		}
		data = append(data, strings.TrimPrefix(value, " "))
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%w: %w", errStreamRead, err)
	}
	_, err := dispatch()
	return err
}

func handlePayload(payload string, yield func(string) error) (bool, error) {
	if strings.TrimSpace(payload) == "[DONE]" {
		return true, nil
	}
	var chunk streamChunk
	if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
		return false, &providerError{message: "The chat provider sent a stream event that couldn't be read."}
	}
	if chunk.Error != nil {
		code := ""
		if text, ok := chunk.Error.Code.(string); ok {
			code = text
		}
		raw, _ := json.Marshal(map[string]any{"error": map[string]any{"message": chunk.Error.Message, "code": code}})
		return false, providerErrorFrom(0, raw)
	}
	if len(chunk.Choices) == 0 {
		return false, nil
	}
	content := chunk.Choices[0].Delta.Content
	if content == nil || *content == "" {
		return false, nil
	}
	return false, yield(*content)
}
