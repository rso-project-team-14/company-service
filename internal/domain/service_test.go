package domain

import (
	"testing"
	"time"
)

func TestPing(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	fixed := time.Date(2026, 11, 9, 13, 0, 0, 0, loc)
	s := New("company-membership", "0.1.0", func() time.Time { return fixed })

	got := s.Ping()
	if got.Service != "company-membership" || got.Version != "0.1.0" {
		t.Errorf("unexpected ping: %+v", got)
	}
	if got.Time.Location() != time.UTC || !got.Time.Equal(fixed) {
		t.Errorf("time not the same instant in UTC: %v", got.Time)
	}
}

func TestStartState(t *testing.T) {
	s := New("a", "b", time.Now)
	if s.Started() || s.Ready() {
		t.Error("must not be started or ready before MarkStarted")
	}
	if !s.Live() {
		t.Error("must be live from the beginning")
	}
	s.MarkStarted()
	if !s.Started() || !s.Ready() {
		t.Error("must be started and ready after MarkStarted")
	}
}
