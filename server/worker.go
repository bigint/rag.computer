package main

import (
	"errors"
	"log/slog"
	"time"

	"github.com/bigint/rag.computer/server/api"
	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/logging"
	"github.com/bigint/rag.computer/server/tasks"
)

func runWorker() int {
	return start(workState)
}

func workState(cfg config.Config, state *api.AppState) error {
	t := tasks.New()
	spawnWork(state, t, false)
	signalled := logging.ShutdownSignal()
	slog.Info("bigRAG is working", "workers", cfg.Workers, "version", cfg.Version)

	var outcome error
	select {
	case <-t.Failed():
		outcome = errors.New("a background task panicked")
	case <-signalled.Done():
	}
	t.Shutdown(time.Now().Add(shutdownTimeout))
	return outcome
}
