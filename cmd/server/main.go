package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/rs/zerolog/log"

    "logix-auth/internal/db"
    httpapi "logix-auth/internal/httpapi"
    "logix-auth/internal/util"
)

func main() {
    cfg := util.LoadConfig()
    util.SetupLogger(cfg)

    pool := db.MustConnect(cfg)
    defer pool.Close()

    if cfg.DBRunMigrations {
        db.MustMigrate(cfg)
    }

    router := httpapi.NewRouter(cfg, pool)

    srv := &http.Server{Addr: cfg.HTTPAddress(), Handler: router}

    go func() {
        log.Info().Str("addr", cfg.HTTPAddress()).Msg("http: starting server")
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("http: server error")
        }
    }()

    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Error().Err(err).Msg("http: graceful shutdown failed")
    }
    log.Info().Msg("http: server stopped")
}
