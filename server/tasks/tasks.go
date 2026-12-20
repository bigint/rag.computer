package tasks

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

type Tasks struct {
	groups []*Group
	failed context.Context
	fail   context.CancelFunc
}

type Group struct {
	name   string
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	fail   context.CancelFunc
}

func New() *Tasks {
	failed, fail := context.WithCancel(context.Background())
	return &Tasks{failed: failed, fail: fail}
}

func (t *Tasks) Sub() *Tasks {
	return &Tasks{failed: t.failed, fail: t.fail}
}

func (t *Tasks) Failed() <-chan struct{} {
	return t.failed.Done()
}

func (t *Tasks) Group(name string) *Group {
	ctx, cancel := context.WithCancel(context.Background())
	group := &Group{name: name, ctx: ctx, cancel: cancel, fail: t.fail}
	t.groups = append(t.groups, group)
	return group
}

func (t *Tasks) Cancel(name string) {
	for _, group := range t.groups {
		if group.name == name {
			group.cancel()
			return
		}
	}
}

func (t *Tasks) Shutdown(deadline time.Time) {
	for i := len(t.groups) - 1; i >= 0; i-- {
		group := t.groups[i]
		group.cancel()
		stopped := make(chan struct{})
		go func() {
			group.wg.Wait()
			close(stopped)
		}()
		timer := time.NewTimer(time.Until(deadline))
		select {
		case <-stopped:
		case <-timer.C:
			select {
			case <-stopped:
			default:
				slog.Error("background tasks are still running; going on without them", "group", group.name)
			}
		}
		timer.Stop()
	}
}

func (g *Group) Context() context.Context {
	return g.ctx
}

func (g *Group) Go(task func()) {
	g.wg.Go(func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			slog.Error("panicked", "panic", fmt.Sprintf("%v\n%s", recovered, debug.Stack()))
			slog.Error("a background task panicked; stopping", "group", g.name)
			g.fail()
		}()
		task()
	})
}

func (g *Group) Run(task func(ctx context.Context)) {
	ctx := g.ctx
	g.Go(func() { task(ctx) })
}
