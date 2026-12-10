// Command company-membership starts the company-membership service.
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rso-project-team-14/company-service/internal/config"
	"github.com/rso-project-team-14/company-service/internal/domain"
	apihttp "github.com/rso-project-team-14/company-service/internal/http"
)

const version = "0.1.0"

func main() {
	if err := run(); err != nil {
		newLogger(os.Stdout, slog.LevelInfo).Error("service stopped", "error", err.Error())
		os.Exit(1)
	}
}

// newLogger returns a JSON logger whose timestamps are UTC.
func newLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
				a.Value = slog.TimeValue(a.Value.Time().UTC())
			}
			return a
		},
	}))
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := newLogger(os.Stdout, cfg.LogLevel).With("service", cfg.ServiceName)

	svc := domain.New(cfg.ServiceName, version, time.Now)
	srv := &http.Server{
		Handler:           apihttp.NewRouter(svc, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return err
	}
	svc.MarkStarted()
	logger.Info("listening", "addr", ln.Addr().String(), "version", version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
