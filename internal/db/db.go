package db

import (
    "context"
    "fmt"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
    cfg, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("parse dsn: %w", err)
    }
    cfg.MaxConns = 10
    cfg.MinConns = 0
    cfg.MaxConnLifetime = time.Hour
    cfg.MaxConnIdleTime = 30 * time.Minute
    pool, err := pgxpool.NewWithConfig(ctx, cfg)
    if err != nil {
        return nil, fmt.Errorf("connect: %w", err)
    }
    return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
    stmts := []string{
        `CREATE TABLE IF NOT EXISTS urls (
            id BIGSERIAL PRIMARY KEY,
            code TEXT NOT NULL UNIQUE,
            original_url TEXT NOT NULL,
            created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
            expires_at TIMESTAMPTZ NULL,
            click_count BIGINT NOT NULL DEFAULT 0,
            last_accessed_at TIMESTAMPTZ NULL
        )`,
        `CREATE INDEX IF NOT EXISTS idx_urls_code ON urls (code)`,
        `CREATE TABLE IF NOT EXISTS clicks (
            id BIGSERIAL PRIMARY KEY,
            url_id BIGINT NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
            ts TIMESTAMPTZ NOT NULL DEFAULT now(),
            ip_hash TEXT NULL,
            user_agent TEXT NULL,
            referer TEXT NULL
        )`,
        `CREATE INDEX IF NOT EXISTS idx_clicks_url_id ON clicks (url_id)`,
    }
    for _, s := range stmts {
        if _, err := pool.Exec(ctx, s); err != nil {
            return fmt.Errorf("migrate: %w", err)
        }
    }
    return nil
}
