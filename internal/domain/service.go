// Package domain holds the logic of the service. It knows nothing about HTTP.
package domain

import (
	"sync/atomic"
	"time"
)

// PingResult is the answer to a ping.
type PingResult struct {
	Service string
	Version string
	Time    time.Time // UTC
}

// Service is the logic of company-membership. In Stage 1 it only builds the
// ping answer and tracks its own start state.
type Service struct {
	name    string
	version string
	now     func() time.Time
	started atomic.Bool
}

// New creates the service. now is the clock (time.Now in production).
func New(name, version string, now func() time.Time) *Service {
	return &Service{name: name, version: version, now: now}
}

// Ping returns the static ping answer with the current UTC time.
func (s *Service) Ping() PingResult {
	return PingResult{Service: s.name, Version: s.version, Time: s.now().UTC()}
}

// MarkStarted records that startup is finished.
func (s *Service) MarkStarted() { s.started.Store(true) }

// Started reports whether startup is finished.
func (s *Service) Started() bool { return s.started.Load() }

// Ready reports whether the service can handle requests. With no database or
// outgoing calls yet, it is ready once it has started.
func (s *Service) Ready() bool { return s.Started() }

// Live reports whether the process is alive. It checks no dependencies.
func (s *Service) Live() bool { return true }
