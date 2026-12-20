package api

import (
	"net/http"
	"slices"

	"github.com/bigint/rag.computer/server/httpapi"
)

func (s *AppState) routes() httpapi.Routes {
	return slices.Concat(
		s.authRoutes(),
		s.healthRoutes(),
		s.usersRoutes(),
		s.apikeysRoutes(),
		s.mcpserversRoutes(),
		s.preferencesRoutes(),
		s.settingsRoutes(),
		s.accessRoutes(),
		s.auditRoutes(),
		s.presetsRoutes(),
		s.collectionsRoutes(),
		s.statsRoutes(),
		s.documentsRoutes(),
		s.uploadsRoutes(),
		s.queryRoutes(),
		s.vectorsRoutes(),
		s.evaluationRoutes(),
		s.chatRoutes(),
		s.webhooksRoutes(),
		s.connectorsRoutes(),
	)
}

func (s *AppState) Router(others httpapi.Routes, fallback http.Handler) http.Handler {
	mux := httpapi.NewMux(httpapi.Unrouted(fallback), httpapi.WrongMethod)
	mux.Add(s.routes())
	mux.Add(others)
	return s.authenticate(mux)
}
