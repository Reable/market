package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Reable/market/internal/config"
	"github.com/Reable/market/internal/modules/user"
	"github.com/Reable/market/internal/platform/httpserver"
	"github.com/Reable/market/internal/platform/postgres"
	transporthttp "github.com/Reable/market/internal/transport/http/handler"
)

type App struct {
	cfg    *config.Config
	log    *slog.Logger
	server *httpserver.Server
	closes []func() error
}

func New(ctx context.Context, cfg *config.Config, log *slog.Logger) (*App, error) {
	app := &App{cfg: cfg, log: log}

	db, err := postgres.LoadPostgres(ctx, cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to load postgres: %w", err)
	}
	app.closes = append(app.closes, func() error { db.Close(); return nil })

	userModule := user.New(user.Deps{DB: db, Log: log})

	router := transporthttp.NewRouter(userModule)
	app.server = httpserver.New(cfg.HTTP, router)

	return app, nil
}

func (app *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		app.log.Info("http server started", "addr", app.cfg.HTTP.Addr)
		errCh <- app.server.Start()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	app.log.Info("shutdown down")
	shutdownCtx, cansel := context.WithTimeout(context.Background(), app.cfg.HTTP.ShutdownTimeout)
	defer cansel()

	return app.server.Shutdown(shutdownCtx)
}

func (app *App) Close() {
	for i := len(app.closes) - 1; i >= 0; i-- {
		if err := app.closes[i](); err != nil {
			app.log.Error("close resource", "err", err)
		}
	}
}
