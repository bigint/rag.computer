package connectors

import (
	"errors"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vault"
	"github.com/bigint/rag.computer/server/vectors"
	"github.com/bigint/rag.computer/server/webhooks"
)

const Channel = "connectors"

var (
	ErrNoSource       = errors.New("No such S3 source.")
	ErrNoCollection   = errors.New("No such collection.")
	ErrAlreadySyncing = errors.New("This source is already syncing.")
	ErrCredentials    = errors.New("Rotate the S3 access key ID and secret access key together.")
	ErrBucket         = errors.New("Set the S3 bucket.")
)

type Provider struct {
	Slug        string
	Kind        model.ConnectorProvider
	DisplayName string
}

var providers = map[string]Provider{
	"s3": {Slug: "s3", Kind: model.ConnectorS3, DisplayName: "S3 / R2"},
}

func Lookup(slug string) (Provider, bool) {
	p, ok := providers[slug]
	return p, ok
}

type Service struct {
	core    *core.Core
	hooks   *webhooks.Service
	vectors *vectors.Store
}

func New(c *core.Core, w *webhooks.Service, _ *ingest.Worker) *Service {
	return &Service{core: c, hooks: w, vectors: vectors.New(c)}
}

func accessKeyBinding(source uuid.UUID) vault.Binding {
	return vault.Bind("connector-source", source.String(), "access-key-id")
}

func secretKeyBinding(source uuid.UUID) vault.Binding {
	return vault.Bind("connector-source", source.String(), "secret-access-key")
}

func sessionTokenBinding(source uuid.UUID) vault.Binding {
	return vault.Bind("connector-source", source.String(), "session-token")
}
