package api

import (
	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/chat"
	"github.com/bigint/rag.computer/server/connectors"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/search"
	"github.com/bigint/rag.computer/server/vectors"
	"github.com/bigint/rag.computer/server/webhooks"
)

type AppState struct {
	Core       *core.Core
	Embed      *embed.Service
	Vectors    *vectors.Store
	Search     *search.Service
	Ingest     *ingest.Worker
	Chat       *chat.Service
	Webhooks   *webhooks.Service
	Connectors *connectors.Service
	Converter  *convert.Converter
	Access     *accesslog.Log
}
