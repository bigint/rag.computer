package chat

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
)

const (
	heartbeatFrame = ": heartbeat\n\n"
	doneFrame      = "data: [DONE]\n\n"
)

type event struct {
	name string
	data any
}

func (s *Service) Complete(ctx context.Context, caller Caller, c *catalog.Collection, req model.ChatCreateRequest) (model.ChatCreateResponse, error) {
	turn, err := s.Prepare(ctx, caller, c, req)
	if err != nil {
		return model.ChatCreateResponse{}, err
	}
	content, err := s.complete(ctx, caller.UserID, turn.call())
	if err != nil && !errors.Is(err, errNoChoices) {
		slog.Warn("chat completion failed", "collection", turn.Collection, "error", PublicMessage(err))
		return model.ChatCreateResponse{}, err
	}
	timings := turn.Timings
	return model.ChatCreateResponse{
		Message:          turn.UserMessage,
		AssistantMessage: turn.assistantMessage(content),
		Sources:          turn.Sources,
		Timings:          &timings,
	}, nil
}

func (s *Service) Stream(w http.ResponseWriter, r *http.Request, caller Caller, c *catalog.Collection, req model.ChatCreateRequest) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	events := make(chan event)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer close(events)
		s.produce(ctx, caller, c, req, func(name string, data any) bool {
			select {
			case events <- event{name: name, data: data}:
				return true
			case <-ctx.Done():
				return false
			}
		})
	}()
	defer func() {
		cancel()
		<-finished
	}()

	header := w.Header()
	header.Set("Content-Type", "text/event-stream; charset=utf-8")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	out := sseWriter{w: w, rc: http.NewResponseController(w)}
	if !out.send(heartbeatFrame) {
		return
	}
	timer := time.NewTimer(heartbeatInterval)
	defer timer.Stop()
	for {
		var ok bool
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			ok = out.send(heartbeatFrame)
		case ev, open := <-events:
			if !open {
				if ctx.Err() == nil {
					out.send(doneFrame)
				}
				return
			}
			ok = out.send(frame(ev))
		}
		if !ok {
			return
		}
		timer.Reset(heartbeatInterval)
	}
}

func (s *Service) produce(ctx context.Context, caller Caller, c *catalog.Collection, req model.ChatCreateRequest,
	emit func(name string, data any) bool) {
	turn, err := s.Prepare(ctx, caller, c, req)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("chat stream setup failed", "collection", c.Name, "error", PublicMessage(err))
			emit("error", model.ChatErrorEvent{Error: PublicMessage(err)})
		}
		return
	}
	if !emit("user_message", turn.UserMessage) {
		return
	}
	if !emit("sources", model.ChatSourcesEvent{Collection: turn.Collection, Sources: turn.Sources, Timings: turn.Timings}) {
		return
	}
	var content []byte
	err = s.streamCompletion(ctx, caller.UserID, turn.call(), func(delta string) error {
		content = append(content, delta...)
		if !emit("delta", model.ChatDeltaEvent{Delta: delta}) {
			return ctx.Err()
		}
		return nil
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("chat stream failed", "collection", turn.Collection, "error", PublicMessage(err))
			emit("error", model.ChatErrorEvent{Error: PublicMessage(err)})
		}
		return
	}
	if !emit("assistant_message", turn.assistantMessage(string(content))) {
		return
	}
	emit("done", map[string]any{})
}

func frame(ev event) string {
	payload, err := json.Marshal(ev.data, json.Deterministic(true))
	if err != nil {
		payload, _ = json.Marshal(model.ChatErrorEvent{Error: msgChatFailed})
		return "event: error\ndata: " + string(payload) + "\n\n"
	}
	return "event: " + ev.name + "\ndata: " + string(payload) + "\n\n"
}

type sseWriter struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

func (o sseWriter) send(text string) bool {
	if _, err := o.w.Write([]byte(text)); err != nil {
		return false
	}
	return o.rc.Flush() == nil
}
