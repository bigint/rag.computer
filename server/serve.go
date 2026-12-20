package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/bigint/rag.computer/server/api"
	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/idempotency"
	"github.com/bigint/rag.computer/server/listen"
	"github.com/bigint/rag.computer/server/live"
	"github.com/bigint/rag.computer/server/logging"
	"github.com/bigint/rag.computer/server/mcp"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/tasks"
	"github.com/bigint/rag.computer/server/vault"
	"github.com/bigint/rag.computer/server/web"
)

const (
	drainTimeout    = 10 * time.Second
	shutdownTimeout = 25 * time.Second
)

func runServe() int {
	return start(serveState)
}

func start(run func(cfg config.Config, state *api.AppState) error) int {
	logging.Init()
	cfg, err := config.FromEnv()
	if err != nil {
		slog.Error("can't start: fix the configuration", "error", err.Error())
		return logging.ExitConfig
	}
	err = open(cfg, run)
	if err == nil {
		return 0
	}
	slog.Error("stopped", "error", err.Error())
	if errors.Is(err, store.ErrURL) || errors.Is(err, vault.ErrWrongKey) {
		return logging.ExitConfig
	}
	return 1
}

func open(cfg config.Config, run func(cfg config.Config, state *api.AppState) error) error {
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	state, err := build(ctx, cfg, st)
	if err != nil {
		return err
	}
	return run(cfg, state)
}

func serveState(cfg config.Config, state *api.AppState) error {
	if err := announceSetup(context.Background(), state); err != nil {
		return err
	}
	t := tasks.New()
	spawnWork(state, t, true)

	signalled := logging.ShutdownSignal()

	listener, err := net.Listen("tcp", ":"+strconv.Itoa(int(cfg.Port)))
	if err != nil {
		t.Shutdown(time.Now().Add(shutdownTimeout))
		return fmt.Errorf("listen: %w", err)
	}
	stop, stopServing := context.WithCancel(context.Background())
	defer stopServing()
	served := make(chan struct{})
	go func() {
		defer close(served)
		listen.Serve(stop, listener, handler(state), drainTimeout)
	}()
	slog.Info("bigRAG is listening", "port", cfg.Port, "version", cfg.Version)

	var outcome error
	stoppedServing := false
	select {
	case <-served:
		stoppedServing = true
	case <-t.Failed():
		outcome = errors.New("a background task panicked")
	case <-signalled.Done():
	}
	deadline := time.Now().Add(shutdownTimeout)
	if stoppedServing {
		t.Shutdown(deadline)
		return errors.New("the server stopped")
	}
	t.Cancel("leader")
	stopServing()
	<-served
	t.Shutdown(deadline)
	return outcome
}

func handler(s *api.AppState) http.Handler {
	routes := s.Router(otherRoutes(s), spa(s.Core.Config))
	routes = idempotency.Middleware(s.Core)(routes)
	routes = s.Access.Middleware(routes)
	return siteChecks(routes, s.Core.Config, s.Core.Settings)
}

func otherRoutes(s *api.AppState) httpapi.Routes {
	liveHandler := &live.Handler{
		Hub:          s.Core.Live,
		Origin:       s.Core.Config.Origin(),
		Authenticate: s.LiveAuthenticate,
	}
	mcpHandler := httpapi.Wrap(mcp.Handler(s))
	return slices.Concat(
		liveHandler.Routes(),
		httpapi.Routes{
			{Pattern: "GET /up", Handler: upHandler(s.Core.Store)},
			{Pattern: "/mcp", Handler: mcpHandler},
			{Pattern: "/mcp/", Handler: mcpHandler},
		},
	)
}

func upHandler(st *store.Store) httpapi.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if err := st.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return nil
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func spa(cfg config.Config) http.Handler {
	if cfg.WebDir == "" {
		return nil
	}
	return &web.Files{Dir: cfg.WebDir}
}
