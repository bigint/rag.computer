package hub

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"time"

	"github.com/bigint/rag.computer/server/store"
)

const Channel = "bigrag_live"

const maxPayload = 7000

const retry = time.Second

type signal struct {
	Topics []string `json:"topics"`
}

func (h *Hub) sayTopics(topics []Topic) {
	batch := []string{}
	size := 0
	for _, topic := range topics {
		text := topic.String()
		if size+len(text)+3 > maxPayload {
			h.say(batch)
			batch = []string{}
			size = 0
		}
		size += len(text) + 3
		batch = append(batch, text)
	}
	if len(batch) > 0 {
		h.say(batch)
	}
}

func (h *Hub) say(topics []string) {
	payload, _ := json.Marshal(signal{Topics: topics})
	h.said.push(string(payload))
}

func (h *Hub) sendSignals(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.said.ready:
		}
		for _, payload := range h.said.take() {
			if ctx.Err() != nil {
				return
			}
			if err := h.store.Notify(ctx, Channel, payload); err != nil {
				slog.Warn("live: couldn't signal the other replicas", "error", err.Error())
				h.heard(payload)
			}
		}
	}
}

func (h *Hub) heard(payload string) {
	var said signal
	if err := json.Unmarshal([]byte(payload), &said); err != nil {
		return
	}
	topics := make([]Topic, 0, len(said.Topics))
	for _, text := range said.Topics {
		if topic, ok := ParseTopic(text); ok {
			topics = append(topics, topic)
		}
	}
	h.fanOut(topics)
}

func (h *Hub) listen(ctx context.Context) {
	for {
		listener, err := h.store.Listener(ctx, Channel)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("live: couldn't listen for signals", "error", err.Error())
			if !Sleep(ctx, retry) {
				return
			}
			continue
		}
		h.hear(ctx, listener)
		listener.Close()
		if ctx.Err() != nil {
			return
		}
	}
}

func (h *Hub) hear(ctx context.Context, listener *store.Listener) {
	for {
		notification, err := listener.Receive(ctx)
		if ctx.Err() != nil {
			return
		}
		switch {
		case err != nil:
			slog.Warn("live: lost the signals", "error", err.Error())
			h.RefreshAll()
			return
		case notification == nil:
			h.RefreshAll()
		default:
			h.heard(notification.Payload)
		}
	}
}
