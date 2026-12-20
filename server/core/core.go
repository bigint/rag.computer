package core

import (
	"context"

	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

type Core struct {
	Config   config.Config
	Store    *store.Store
	Vault    *vault.Vault
	Settings *settings.Settings
	Live     *hub.Hub
	Storage  *storage.Storage
}

func New(ctx context.Context, cfg config.Config, st *store.Store) (*Core, error) {
	v := vault.New(cfg.SecretsKey)
	if err := vault.CheckKey(ctx, st, v); err != nil {
		return nil, err
	}
	files, err := storage.New(cfg)
	if err != nil {
		return nil, err
	}
	return &Core{
		Config:   cfg,
		Store:    st,
		Vault:    v,
		Settings: settings.New(st, v, cfg),
		Live:     hub.New(st),
		Storage:  files,
	}, nil
}
