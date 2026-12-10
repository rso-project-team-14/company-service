// Package http is the HTTP side of the service: router, handlers, middleware.
package http

import (
	"log/slog"
	"net/http"

	"github.com/rso-project-team-14/company-service/internal/domain"
)

// NewRouter builds the HTTP handler for the service.
func NewRouter(svc *domain.Service, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	get(mux, "/health/started", probe(svc.Started))
	get(mux, "/health/ready", probe(svc.Ready))
	get(mux, "/health/live", probe(svc.Live))
	get(mux, "/api/v1/ping", ping(svc))

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, http.StatusNotFound, "no such resource")
	})

	return withMiddleware(mux, logger)
}

// get registers a GET route (which also serves HEAD); any other method on the
// path gets a 405 problem.
func get(mux *http.ServeMux, path string, h http.HandlerFunc) {
	mux.HandleFunc("GET "+path, h)
	mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		writeProblem(w, http.StatusMethodNotAllowed, "method not allowed")
	})
}
