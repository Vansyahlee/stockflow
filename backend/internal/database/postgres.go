package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig("")

	if err != nil {
		return nil, errors.New("konfigurasi PostgreSQL tidak valid; periksa variabel PG di environment")
	}

	poolConfig.ConnConfig.ConnectTimeout = 4 * time.Second
	poolConfig.MaxConns = 4

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)

	if err != nil {
		return nil, err
	}

	//test connection to PostgreSQL
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
