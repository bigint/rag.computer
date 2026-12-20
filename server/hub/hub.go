package hub

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bigint/rag.computer/server/store"
)

const RenewEvery = 10 * time.Second

const Silence = 75 * time.Second

const gather = 50 * time.Millisecond

const minGap = 500 * time.Millisecond

type Hub struct {
	store *store.Store
	wake  chan struct{}
	said  *queue[string]

	movedMu sync.Mutex
	pending map[Topic]struct{}

	mu     sync.Mutex
	topics map[Topic]map[connID]Outbox

	shutdown context.Context
	cancel   context.CancelFunc
	lastID   atomic.Uint64
}

type queue[T any] struct {
	mu    sync.Mutex
	items []T
	ready chan struct{}
}

func newQueue[T any]() *queue[T] {
	return &queue[T]{ready: make(chan struct{}, 1)}
}

func (q *queue[T]) push(item T) {
	q.mu.Lock()
	q.items = append(q.items, item)
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *queue[T]) take() []T {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := q.items
	q.items = nil
	return items
}

func New(st *store.Store) *Hub {
	shutdown, cancel := context.WithCancel(context.Background())
	return &Hub{
		store:    st,
		wake:     make(chan struct{}, 1),
		said:     newQueue[string](),
		pending:  map[Topic]struct{}{},
		topics:   map[Topic]map[connID]Outbox{},
		shutdown: shutdown,
		cancel:   cancel,
	}
}

func (h *Hub) Changed(topics ...Topic) {
	if len(topics) == 0 {
		return
	}
	h.movedMu.Lock()
	for _, topic := range topics {
		h.pending[topic] = struct{}{}
	}
	h.movedMu.Unlock()
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func (h *Hub) Run(ctx context.Context) {
	defer h.cancel()
	var wg sync.WaitGroup
	wg.Go(func() { h.listen(ctx) })
	wg.Go(func() { h.sendSignals(ctx) })
	defer wg.Wait()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.wake:
			if !Sleep(ctx, gather) {
				return
			}
			h.announce()
			if !Sleep(ctx, minGap) {
				return
			}
		}
	}
}

func (h *Hub) announce() {
	h.movedMu.Lock()
	pending := h.pending
	h.pending = map[Topic]struct{}{}
	h.movedMu.Unlock()
	h.sayTopics(Sorted(pending))
}

func (h *Hub) fanOut(topics []Topic) {
	h.mu.Lock()
	defer h.mu.Unlock()
	lines := map[connID]Outbox{}
	for _, topic := range topics {
		for id, outbox := range h.topics[topic] {
			lines[id] = outbox
		}
	}
	refresh(lines)
}

func (h *Hub) RefreshAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	lines := map[connID]Outbox{}
	for _, set := range h.topics {
		for id, outbox := range set {
			lines[id] = outbox
		}
	}
	refresh(lines)
}

func refresh(lines map[connID]Outbox) {
	for _, outbox := range lines {
		outbox.Send(refreshMessage)
	}
}

func Sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
