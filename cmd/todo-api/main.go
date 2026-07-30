// Command todo-api is the entrypoint for the Todo REST service. It loads and
// validates configuration, installs signal-based cancellation, and delegates all
// wiring and serving to the app composition root.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/MussaShaukenov/todo-list/internal/app"
	"github.com/MussaShaukenov/todo-list/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		log.Fatalf("run: %v", err)
	}
}
