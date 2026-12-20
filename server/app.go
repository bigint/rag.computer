package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/api"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/chat"
	"github.com/bigint/rag.computer/server/cleanup"
	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/connectors"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/logging"
	"github.com/bigint/rag.computer/server/search"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/tasks"
	"github.com/bigint/rag.computer/server/vectors"
	"github.com/bigint/rag.computer/server/webhooks"
)

func build(ctx context.Context, cfg config.Config, st *store.Store) (*api.AppState, error) {
	c, err := core.New(ctx, cfg, st)
	if err != nil {
		return nil, err
	}
	embedder := embed.New(c)
	vectorStore := vectors.New(c)
	converter := convert.New(c)
	searcher := search.New(c, embedder, vectorStore)
	worker := ingest.New(c, embedder, vectorStore, converter)
	hooks := webhooks.New(c)
	return &api.AppState{
		Core:       c,
		Embed:      embedder,
		Vectors:    vectorStore,
		Search:     searcher,
		Ingest:     worker,
		Chat:       chat.New(c, searcher, vectorStore),
		Webhooks:   hooks,
		Connectors: connectors.New(c, hooks, worker),
		Converter:  converter,
		Access:     accesslog.New(c),
	}, nil
}

func spawnWork(s *api.AppState, t *tasks.Tasks, serving bool) {
	live := t.Group("live")
	live.Run(s.Core.Live.Run)
	live.Run(s.Core.Settings.Run)

	work := t.Group("work")
	work.Run(s.Ingest.Run)
	work.Run(s.Webhooks.Run)
	work.Run(s.Connectors.Run)
	if serving {
		work.Run(s.Access.Run)
	}

	spawnLeader(s, t)
}

func leadWork(s *api.AppState, jobs *tasks.Tasks) {
	group := jobs.Group("lead")
	group.Run(s.Embed.Lead)
	group.Run(s.Ingest.Lead)
	group.Run(s.Connectors.Lead)
	group.Run(func(ctx context.Context) { cleanup.Lead(ctx, s.Core) })
}

func announceSetup(ctx context.Context, s *api.AppState) error {
	var hasUser bool
	err := s.Core.Store.Read().QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users)").Scan(&hasUser)
	if err != nil {
		return fmt.Errorf("look for a user: %w", err)
	}
	if hasUser {
		return nil
	}
	if logging.IsTerminal(os.Stdout) {
		logging.Announce(fmt.Sprintf("bigRAG setup code: %s", auth.SetupCode(s.Core.Config.SecretKey)))
		return nil
	}
	logging.Announce("No account yet: print the setup code with: docker compose exec bigrag bigrag setup-code")
	return nil
}
