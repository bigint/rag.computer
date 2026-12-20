package mcp

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

type caller interface {
	call(ctx context.Context, method, path string, query url.Values, body []byte) (int, []byte, error)
}

type client struct {
	caller caller
}

type errorReply struct {
	Error  string              `json:"error"`
	Detail string              `json:"detail"`
	Errors map[string][]string `json:"errors"`
}

type whoamiReply struct {
	Collection *string `json:"collection"`
}

var errKeyRejected = errors.New("the API key was rejected (401); check BIGRAG_API_KEY or --api-key")

func (c *client) get(ctx context.Context, path string, query url.Values) (jsontext.Value, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

func (c *client) post(ctx context.Context, path string, body any) (jsontext.Value, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, http.MethodPost, path, nil, payload)
}

func (c *client) send(ctx context.Context, method, path string, query url.Values, body []byte) (jsontext.Value, error) {
	status, data, err := c.caller.call(ctx, method, path, query, body)
	if err != nil {
		return nil, err
	}
	if status >= 200 && status < 300 {
		return jsontext.Value(data), nil
	}
	return nil, replyError(status, data)
}

func (c *client) pinnedCollection(ctx context.Context) (string, error) {
	status, data, err := c.caller.call(ctx, http.MethodGet, "/v1/auth/whoami", nil, nil)
	if err != nil {
		return "", err
	}
	if status == http.StatusUnauthorized {
		return "", errKeyRejected
	}
	if status < 200 || status >= 300 {
		return "", replyError(status, data)
	}
	var reply whoamiReply
	if err := json.Unmarshal(data, &reply); err != nil {
		return "", fmt.Errorf("bigRAG sent an unreadable whoami reply: %w", err)
	}
	if reply.Collection == nil {
		return "", nil
	}
	return *reply.Collection, nil
}

func replyError(status int, data []byte) error {
	if status >= 500 {
		return fmt.Errorf("bigRAG %d: the server failed to answer; try again later.", status)
	}
	var reply errorReply
	if err := json.Unmarshal(data, &reply); err != nil {
		text := strings.TrimSpace(string(data))
		if text == "" {
			text = http.StatusText(status)
		}
		return fmt.Errorf("bigRAG %d: %s", status, text)
	}
	message := reply.Error
	if message == "" {
		message = reply.Detail
	}
	if message == "" {
		message = http.StatusText(status)
	}
	if len(reply.Errors) > 0 {
		message += " " + fieldProblems(reply.Errors)
	}
	return fmt.Errorf("bigRAG %d: %s", status, message)
}

func fieldProblems(problems map[string][]string) string {
	fields := make([]string, 0, len(problems))
	for field := range problems {
		fields = append(fields, field)
	}
	slices.Sort(fields)
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, field+": "+strings.Join(problems[field], " "))
	}
	return strings.Join(parts, "; ")
}

type handlerCaller struct {
	handler    http.Handler
	remoteAddr string
	header     http.Header
}

var forwardedHeaders = [...]string{"Authorization", "X-Forwarded-For", "X-Real-IP", "X-Request-ID"}

func (h handlerCaller) call(ctx context.Context, method, path string, query url.Values, body []byte) (int, []byte, error) {
	target := "http://bigrag.internal" + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", "bigrag-mcp-http/1.0")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, name := range forwardedHeaders {
		if value := h.header.Get(name); value != "" {
			req.Header.Set(name, value)
		}
	}
	req.RemoteAddr = h.remoteAddr
	rec := &recorder{header: http.Header{}}
	h.handler.ServeHTTP(rec, req)
	if rec.status == 0 {
		rec.status = http.StatusOK
	}
	return rec.status, rec.body.Bytes(), nil
}

type recorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *recorder) Header() http.Header {
	return r.header
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

func (r *recorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(data)
}
