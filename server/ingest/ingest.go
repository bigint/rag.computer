package ingest

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	Channel      = "ingest"
	MaxAttempts  = 3
	pollEvery    = 5 * time.Second
	listenRetry  = 5 * time.Second
	leaseFor     = 30 * time.Minute
	renewEvery   = 60 * time.Second
	releaseLimit = 10 * time.Second
)

type Worker struct {
	core      *core.Core
	embed     *embed.Service
	vectors   *vectors.Store
	converter *convert.Converter
	bell      *bell
}

func New(c *core.Core, e *embed.Service, v *vectors.Store, cv *convert.Converter) *Worker {
	return &Worker{core: c, embed: e, vectors: v, converter: cv, bell: newBell()}
}

func Notify(ctx context.Context, db store.DB) error {
	_, err := db.Exec(ctx, "SELECT pg_notify($1, '')", Channel)
	return err
}

func (w *Worker) Wake() {
	w.bell.ring()
}

func (w *Worker) Run(ctx context.Context) {
	workers := w.core.Config.Workers
	if workers <= 0 {
		<-ctx.Done()
		return
	}
	var running sync.WaitGroup
	running.Go(func() { w.listen(ctx) })
	for range workers {
		running.Go(func() { w.work(ctx) })
	}
	running.Go(func() { w.enrichLoop(ctx) })
	running.Wait()
}

func (w *Worker) listen(ctx context.Context) {
	said := false
	for ctx.Err() == nil {
		signals, err := w.core.Store.Listen(ctx, Channel)
		if err != nil {
			if !said {
				slog.Warn("ingest: couldn't listen for new documents; polling instead", "error", err.Error())
				said = true
			}
			if !sleep(ctx, listenRetry) {
				return
			}
			continue
		}
		said = false
		for range signals {
			w.bell.ring()
		}
	}
}

func (w *Worker) work(ctx context.Context) {
	for ctx.Err() == nil {
		woken := w.bell.wait()
		claimed, err := w.claim(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("ingest: couldn't claim a document", "error", err.Error())
		}
		if claimed != nil {
			w.process(ctx, claimed)
			continue
		}
		timer := time.NewTimer(pollEvery)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-woken:
		case <-timer.C:
		}
		timer.Stop()
	}
}

type bell struct {
	mu     sync.Mutex
	signal chan struct{}
}

func newBell() *bell {
	return &bell{signal: make(chan struct{})}
}

func (b *bell) wait() <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.signal
}

func (b *bell) ring() {
	b.mu.Lock()
	defer b.mu.Unlock()
	close(b.signal)
	b.signal = make(chan struct{})
}

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
