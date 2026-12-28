package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/reecewilliams7/go-security-tools/internal/web"
)

// Set at build time via -ldflags "-X main.Version=… -X main.Commit=… -X main.Date=…".
// The -X paths are case-sensitive; keep the Makefile and .goreleaser.yaml in sync.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

const (
	addr            = ":8080"
	shutdownTimeout = 10 * time.Second
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, logger)
	stop()
	if err != nil {
		logger.Error("gst-web stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the web UI until ctx is cancelled, then shuts down gracefully.
func run(ctx context.Context, logger *slog.Logger) error {
	ui, err := web.New(logger)
	if err != nil {
		return fmt.Errorf("building web UI: %w", err)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           ui.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		// Nothing streams, but ten RSA-4096 keys in one request can be slow.
		WriteTimeout: 2 * time.Minute,
	}

	// Bind before reporting ready, so a port conflict is the only thing logged.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", addr, err)
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	logger.Info("gst-web ready", "url", "http://localhost"+addr, "version", Version, "commit", Commit, "built", Date)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serving on %s: %w", addr, err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving on %s: %w", addr, err)
	}
	return nil
}
