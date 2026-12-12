package http

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rso-project-team-14/company-service/internal/domain"
)

var fixedTime = time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

func newTestRouter(started bool, logs io.Writer) http.Handler {
	svc := domain.New("company-membership", "0.1.0", func() time.Time { return fixedTime })
	if started {
		svc.MarkStarted()
	}
	return NewRouter(svc, slog.New(slog.NewJSONHandler(logs, nil)))
}

func do(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthEndpoints(t *testing.T) {
	h := newTestRouter(true, io.Discard)
	for _, path := range []string{"/health/started", "/health/ready", "/health/live"} {
		t.Run(path, func(t *testing.T) {
			rec := do(h, http.MethodGet, path, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("content type %q", ct)
			}
			var body statusBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" {
				t.Errorf("body %q, err %v", rec.Body.String(), err)
			}
		})
	}
}

func TestNotStarted(t *testing.T) {
	h := newTestRouter(false, io.Discard)
	for path, want := range map[string]int{
		"/health/started": http.StatusServiceUnavailable,
		"/health/ready":   http.StatusServiceUnavailable,
		"/health/live":    http.StatusOK,
	} {
		rec := do(h, http.MethodGet, path, nil)
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
		if want != http.StatusOK && rec.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("%s: expected problem+json", path)
		}
	}
}

func TestPing(t *testing.T) {
	rec := do(newTestRouter(true, io.Discard), http.MethodGet, "/api/v1/ping", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"service": "company-membership", "version": "0.1.0", "time": "2026-11-09T12:00:00Z"}
	if len(body) != len(want) {
		t.Errorf("unexpected fields: %v", body)
	}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("%s = %q, want %q", k, body[k], v)
		}
	}
}

func TestProblemResponses(t *testing.T) {
	h := newTestRouter(true, io.Discard)
	tests := []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/nope", http.StatusNotFound},
		{http.MethodPost, "/api/v1/ping", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/health/live", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		rec := do(h, tt.method, tt.path, nil)
		if rec.Code != tt.status {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.path, rec.Code, tt.status)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
			t.Errorf("%s %s: content type %q", tt.method, tt.path, ct)
		}
		if tt.status == http.StatusMethodNotAllowed {
			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Errorf("%s %s: Allow %q, want %q", tt.method, tt.path, got, "GET, HEAD")
			}
		}
		var p problem
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != tt.status || p.Title == "" {
			t.Errorf("%s %s: bad problem body %q", tt.method, tt.path, rec.Body.String())
		}
	}
}

func TestRequestID(t *testing.T) {
	var logs bytes.Buffer
	h := newTestRouter(true, &logs)

	rec := do(h, http.MethodGet, "/api/v1/ping", nil)
	id := rec.Header().Get("X-Request-ID")
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) {
		t.Errorf("generated id %q is not a UUID v4", id)
	}
	if !strings.Contains(logs.String(), id) {
		t.Errorf("log line lacks request id: %s", logs.String())
	}

	logs.Reset()
	rec = do(h, http.MethodGet, "/api/v1/ping", map[string]string{"X-Request-ID": "abc-123"})
	if got := rec.Header().Get("X-Request-ID"); got != "abc-123" {
		t.Errorf("id not echoed: %q", got)
	}
	if !strings.Contains(logs.String(), `"request_id":"abc-123"`) {
		t.Errorf("log line lacks supplied id: %s", logs.String())
	}
}

func TestPanicRecovered(t *testing.T) {
	var logs bytes.Buffer
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := withMiddleware(boom, slog.New(slog.NewJSONHandler(&logs, nil)))

	rec := do(h, http.MethodGet, "/", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("expected problem+json")
	}
	if !strings.Contains(logs.String(), "panic recovered") || !strings.Contains(logs.String(), `"status":500`) {
		t.Errorf("panic not logged: %s", logs.String())
	}
}
