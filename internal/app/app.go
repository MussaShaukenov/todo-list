// Package app is the composition root: it wires configuration, the database
// pool, and the Todo layers (repository -> service -> HTTP handler) together and
// runs the HTTP server with graceful shutdown. Construction happens here and
// only here — no package-level state, no init-time registration.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MussaShaukenov/todo-list/internal/config"
	todohttp "github.com/MussaShaukenov/todo-list/internal/todo/http"
	"github.com/MussaShaukenov/todo-list/internal/todo/repository"
	"github.com/MussaShaukenov/todo-list/internal/todo/service"
)

// Run wires the application and serves HTTP until ctx is cancelled (e.g. on
// SIGINT/SIGTERM), then shuts down gracefully within the configured timeout.
func Run(ctx context.Context, cfg config.Config) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	repo := repository.NewPostgres(pool)
	svc := service.New(repo, time.Now)
	handler := todohttp.NewHandler(svc)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("http server listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		log.Printf("shutting down http server")
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		return nil
	}
}
