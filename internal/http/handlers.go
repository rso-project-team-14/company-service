package http

import (
	"net/http"
	"time"

	"github.com/rso-project-team-14/company-service/internal/domain"
)

type statusBody struct {
	Status string `json:"status"`
}

type pingBody struct {
	Service string `json:"service"`
	Version string `json:"version"`
	Time    string `json:"time"`
}

// probe answers a health check from a logic function.
func probe(ok func() bool) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if ok() {
			writeJSON(w, http.StatusOK, statusBody{Status: "ok"})
			return
		}
		writeProblem(w, http.StatusServiceUnavailable, "service is not ready")
	}
}

func ping(svc *domain.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		p := svc.Ping()
		writeJSON(w, http.StatusOK, pingBody{
			Service: p.Service,
			Version: p.Version,
			Time:    p.Time.Format(time.RFC3339),
		})
	}
}
