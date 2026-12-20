package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/bigint/rag.computer/server/api"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/tasks"
)

const (
	leadKey        int64 = 0x6269_6772_6167_6c64
	leadEvery            = 5 * time.Second
	leadStopWithin       = 30 * time.Second
)

func spawnLeader(s *api.AppState, t *tasks.Tasks) {
	group := t.Group("leader")
	ctx := group.Context()
	group.Go(func() { seekLead(ctx, s, t) })
}

func seekLead(ctx context.Context, s *api.AppState, t *tasks.Tasks) {
	said := false
	for {
		held, err := s.Core.Store.TryLead(ctx, leadKey)
		if ctx.Err() != nil {
			if held != nil {
				held.Release(context.Background())
			}
			return
		}
		switch {
		case err != nil:
			if !said {
				slog.Warn("leader: couldn't ask for the lead", "error", err.Error())
				said = true
			}
		case held != nil:
			said = false
			if !lead(ctx, s, held, t) {
				return
			}
		}
		if !hub.Sleep(ctx, leadEvery) {
			return
		}
	}
}

func lead(ctx context.Context, s *api.AppState, held *store.Held, t *tasks.Tasks) bool {
	slog.Info("leader: this replica runs the background work")
	jobs := t.Sub()
	leadWork(s, jobs)
	defer func() {
		jobs.Shutdown(time.Now().Add(leadStopWithin))
		held.Release(context.Background())
	}()
	for hub.Sleep(ctx, leadEvery) {
		checkCtx, cancel := context.WithTimeout(context.Background(), leadEvery)
		err := held.Check(checkCtx)
		late := errors.Is(checkCtx.Err(), context.DeadlineExceeded)
		cancel()
		if err == nil {
			continue
		}
		if late {
			slog.Warn("leader: Postgres didn't answer in time; giving up the lead")
		} else {
			slog.Warn("leader: lost the lead", "error", err.Error())
		}
		return true
	}
	return false
}
