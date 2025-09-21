package db

import (
    "context"
    "time"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/rs/zerolog/log"
    "logix-auth/internal/util"
)

func MustConnect(cfg util.Config) *pgxpool.Pool {
    pool, err := pgxpool.New(context.Background(), cfg.DBURL)
    if err != nil { log.Fatal().Err(err).Msg("db: connect") }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := pool.Ping(ctx); err != nil { log.Fatal().Err(err).Msg("db: ping") }
    log.Info().Msg("db: connected")
    return pool
}
