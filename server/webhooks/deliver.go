package webhooks

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/urlsafe"
)

const drainLimit = 64 << 10

const msgBlockedPrivate = "Blocked: URL targets a private or internal network"

type outcome struct {
	result   model.WebhookTestResult
	terminal bool
}

func (s *Service) timeout(ctx context.Context) time.Duration {
	return time.Duration(max(s.core.Settings.Int(ctx, settings.WebhookDeliveryTimeout), 1)) * time.Second
}

func (s *Service) client(ctx context.Context) *http.Client {
	client := urlsafe.NewClient(urlsafe.Options{
		AllowPrivate: s.core.Settings.Bool(ctx, settings.AllowLocalWebhooks),
		Timeout:      s.timeout(ctx),
	})
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}

func (s *Service) post(ctx context.Context, target, secret, event, delivery string, payload []byte) outcome {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return failed(nil, "Blocked: "+Sanitize(err.Error()), true)
	}
	signedHeaders(request.Header, payload, secret, event, delivery, time.Now())
	response, err := s.client(ctx).Do(request)
	if err != nil {
		var blocked *urlsafe.Error
		if errors.As(err, &blocked) {
			return failed(nil, "Blocked: "+blocked.Message, true)
		}
		return failed(nil, transportError(err), false)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, drainLimit))
	code := response.StatusCode
	if code >= 200 && code < 300 {
		return outcome{result: model.WebhookTestResult{Status: model.DeliveryDelivered, StatusCode: &code}}
	}
	return failed(&code, fmt.Sprintf("HTTP %d", code), false)
}

func failed(code *int, message string, terminal bool) outcome {
	return outcome{
		result:   model.WebhookTestResult{Status: model.DeliveryFailed, StatusCode: code, Error: &message},
		terminal: terminal,
	}
}

func transportError(err error) string {
	var wrapped *url.Error
	if errors.As(err, &wrapped) {
		err = wrapped.Err
	}
	if message := Sanitize(err.Error()); message != "" {
		return message
	}
	return "Connection failed"
}

func (s *Service) Test(ctx context.Context, target, secret string) model.WebhookTestResult {
	now := time.Now()
	payload, err := json.Marshal(map[string]any{
		"event":     string(model.EventWebhookTest),
		"timestamp": Timestamp(now),
	})
	if err != nil {
		message := "Connection failed"
		return model.WebhookTestResult{Status: model.DeliveryFailed, Error: &message}
	}
	out := s.post(ctx, target, secret, string(model.EventWebhookTest), uuid.Must(uuid.NewV7()).String(), payload)
	if out.result.Status == model.DeliveryFailed && out.result.StatusCode == nil {
		message := "Connection failed"
		if out.terminal {
			message = msgBlockedPrivate
		}
		out.result.Error = &message
	}
	return out.result
}

func (s *Service) Replay(ctx context.Context, target, secret, event string, delivery uuid.UUID, payload map[string]any) model.WebhookTestResult {
	if payload == nil {
		payload = map[string]any{}
	}
	payload["timestamp"] = Timestamp(time.Now())
	body, err := json.Marshal(payload)
	if err != nil {
		message := "The delivery payload couldn't be encoded."
		return model.WebhookTestResult{Status: model.DeliveryFailed, Error: &message}
	}
	out := s.post(ctx, target, secret, event, delivery.String(), body)
	if out.terminal && out.result.StatusCode == nil {
		message := msgBlockedPrivate
		out.result.Error = &message
	}
	return out.result
}
