package mcp

import (
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bigint/rag.computer/server/api"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/httpapi"
)

const maxRequestBytes = 4 << 20

var errBearerOnly = httpapi.ErrCode(http.StatusUnauthorized, "unauthorized",
	"MCP needs an API key sent as a Bearer token.")

func Handler(s *api.AppState) http.Handler {
	rest := s.Router(nil, nil)
	version := s.Core.Config.Version
	streamable := sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		p := auth.From(r.Context())
		pinned := ""
		if p != nil {
			pinned = p.Collection
		}
		backend := &client{caller: handlerCaller{handler: rest, remoteAddr: r.RemoteAddr, header: r.Header.Clone()}}
		return newServer(backend, pinned, version)
	}, &sdk.StreamableHTTPOptions{
		Stateless:                  true,
		JSONResponse:               true,
		DisableLocalhostProtection: true,
		MaxRequestBodyBytes:        maxRequestBytes,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.BearerToken(r); !ok || auth.From(r.Context()) == nil {
			errBearerOnly.Respond(w)
			return
		}
		streamable.ServeHTTP(w, r)
	})
}
