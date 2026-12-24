// Command server runs the Granata backend.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/LuftigerLuca/granata/backend/internal/app"
)

// main only wires the process to the OS; everything else lives in internal/app.
// It is listed in coverage-exclusions.yml.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := app.Run(ctx, os.Getenv, log); err != nil {
		log.Error("backend stopped", "error", err)
		stop()
		os.Exit(1)
	}
}
