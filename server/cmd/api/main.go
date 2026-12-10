package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Reable/market/internal/app"
	"github.com/Reable/market/internal/config"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(log); err != nil {
		log.Error("app stopped with error", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, cansel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cansel()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	a, err := app.New(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("application new error: %w", err)
	}
	defer a.Close()

	return a.Run(ctx)
}
