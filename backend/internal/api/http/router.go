package http

import (
	"net/http"

	"github.com/felix/calculator/backend/internal/observability"
)

func NewRouter(logger observability.Logger) http.Handler {
	h := NewHandlers(logger)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("POST /api/v1/calc", h.Calc)

	return withCORS(mux)
}
