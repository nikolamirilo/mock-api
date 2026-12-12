package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nikolamirilo/mock-api/internal/server"
	"github.com/nikolamirilo/mock-api/internal/store"
	"github.com/nikolamirilo/mock-api/internal/webhook"
)

// @title			Mock API
// @version		1.0
// @description	Social media mock API that serves the same dummy data as JSON, XML, CSV or YAML.
// @description	Every route is also served under /secure/api/... behind a Bearer token or X-API-Key check (see the README for the test credentials).
// @BasePath		/api
func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	s := store.New()
	hooks := webhook.New(s.Webhooks.All, webhook.Options{})
	defer hooks.Wait()

	srv := &http.Server{
		Addr:              net.JoinHostPort("", port()),
		Handler:           server.New(s, hooks),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      45 * time.Second, // above handler.MaxDelay so ?delay= can finish
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}
