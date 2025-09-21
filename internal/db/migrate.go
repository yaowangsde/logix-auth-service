package db

import (
    "database/sql"
    _ "github.com/lib/pq"
    "github.com/pressly/goose/v3"
    "github.com/rs/zerolog/log"
    "logix-auth/internal/util"
)

func MustMigrate(cfg util.Config) {
    db, err := sql.Open("postgres", cfg.DBURL)
    if err != nil { log.Fatal().Err(err).Msg("migrate: open") }
    defer db.Close()
    if err := goose.Up(db, "migrations"); err != nil {
        log.Fatal().Err(err).Msg("migrate: up")
    }
    log.Info().Msg("migrate: complete")
}
