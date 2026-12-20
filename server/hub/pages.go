package hub

import (
	"context"
)

const sendBuffer = 256

const confirmMessage = `{"type":"confirm"}`

const refreshMessage = `{"type":"refresh","data":true}`

type connID = uint64

type Outbox struct {
	messages chan string
	closed   context.Context
	cancel   context.CancelFunc
}

func (o Outbox) Send(message string) {
	if o.closed.Err() != nil {
		return
	}
	select {
	case o.messages <- message:
	default:
	}
}

func (o Outbox) Close() {
	o.cancel()
}

func (o Outbox) Done() <-chan struct{} {
	return o.closed.Done()
}

type Page struct {
	id       connID
	topics   []Topic
	Outbox   Outbox
	Outgoing <-chan string
}

func (h *Hub) Join(topics []Topic) *Page {
	messages := make(chan string, sendBuffer)
	closed, cancel := context.WithCancel(h.shutdown)
	outbox := Outbox{messages: messages, closed: closed, cancel: cancel}
	page := &Page{id: h.lastID.Add(1), topics: topics, Outbox: outbox, Outgoing: messages}
	h.mu.Lock()
	for _, topic := range topics {
		set, ok := h.topics[topic]
		if !ok {
			set = map[connID]Outbox{}
			h.topics[topic] = set
		}
		set[page.id] = outbox
	}
	h.mu.Unlock()
	outbox.Send(confirmMessage)
	return page
}

func (h *Hub) Leave(page *Page) {
	h.mu.Lock()
	for _, topic := range page.topics {
		set, ok := h.topics[topic]
		if !ok {
			continue
		}
		delete(set, page.id)
		if len(set) == 0 {
			delete(h.topics, topic)
		}
	}
	h.mu.Unlock()
	page.Outbox.Close()
}
