package postgres

import (
	"context"

	"github.com/Reable/market/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func LoadPostgres(ctx context.Context, cfg config.DBConfig) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil {
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, err
	}

	return pool, nil
}
