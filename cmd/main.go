package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/FitzRoyHome/fitzroy-server/internal/config"
	"github.com/FitzRoyHome/fitzroy-server/internal/postgres"
	"github.com/FitzRoyHome/fitzroy-server/internal/server"
)

func main() {
	// Root context with signal cancellation for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Load config
	cfg, err := config.LoadConfig("./config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect to Postgres
	postgresService, err := postgres.New(&cfg.Postgres)
	if err != nil {
		slog.Error("failed to connect to postgres",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}
	defer func() {
		slog.Info("closing postgres connection")
		postgresService.Close()
	}()

	// Create and run server
	server := server.NewServer(
		cfg,
	)
	slog.Info(
		"server is running",
		slog.String("address", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)),
	)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("failed to run server", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	<-ctx.Done()
	slog.Info("received shutdown signal, stopping application...")

	server.Close()
	slog.Info("application stopped gracefully")
}
