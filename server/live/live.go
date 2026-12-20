package live

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
)

const maxMessage = 1024

const maxTopics = 32

type Handler struct {
	Hub          *hub.Hub
	Origin       string
	Authenticate func(r *http.Request) (bool, error)
}

func (h *Handler) Routes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /live", Handler: h.serve},
	}
}

func (h *Handler) serve(w http.ResponseWriter, r *http.Request) error {
	signedIn := false
	if h.Authenticate != nil {
		ok, err := h.Authenticate(r)
		if err != nil {
			return httpapi.ErrInternal(err)
		}
		signedIn = ok
	}
	if !signedIn {
		return httpapi.ErrNotSignedIn
	}
	topics, ok := readTopics(r.URL.Query())
	if !ok {
		return httpapi.ErrRouteNotFound
	}
	if !hub.CheckOrigin(w, r, h.Origin) {
		return nil
	}
	read := &atomic.Int64{}
	read.Store(time.Now().UnixNano())
	ws, err := hub.Accept(w, r, maxMessage, func() { read.Store(time.Now().UnixNano()) })
	if err != nil {
		return nil
	}
	h.view(ws, topics, read)
	return nil
}

func readTopics(query url.Values) ([]hub.Topic, bool) {
	if query.Get("stream") != "topics" {
		return nil, false
	}
	set := map[hub.Topic]struct{}{}
	for part := range strings.SplitSeq(query.Get("topics"), ",") {
		topic, ok := hub.ParseTopic(strings.TrimSpace(part))
		if !ok {
			return nil, false
		}
		set[topic] = struct{}{}
	}
	if len(set) == 0 || len(set) > maxTopics {
		return nil, false
	}
	return hub.Sorted(set), true
}

func (h *Handler) view(ws *websocket.Conn, topics []hub.Topic, read *atomic.Int64) {
	defer func() { _ = ws.CloseNow() }()
	page := h.Hub.Join(topics)
	defer h.Hub.Leave(page)

	readCtx, stopReading := context.WithCancel(context.Background())
	defer stopReading()
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			if _, _, err := ws.Read(readCtx); err != nil {
				return
			}
			read.Store(time.Now().UnixNano())
		}
	}()

	pings := time.NewTicker(hub.RenewEvery)
	defer pings.Stop()
	for {
		select {
		case <-page.Outbox.Done():
			hub.Flush(ws, page.Outgoing)
			return
		case message := <-page.Outgoing:
			if !hub.Write(ws, message) {
				return
			}
		case <-pings.C:
			if time.Since(time.Unix(0, read.Load())) >= hub.Silence {
				return
			}
			hub.Ping(ws)
		case <-readDone:
			return
		}
	}
}
