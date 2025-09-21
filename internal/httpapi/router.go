package httpapi

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/jackc/pgx/v5/pgxpool"
    "logix-auth/internal/httpapi/handlers"
    mid "logix-auth/internal/httpapi/middleware"
    "logix-auth/internal/repository"
    "logix-auth/internal/service"
    "logix-auth/internal/util"
)

func NewRouter(cfg util.Config, db *pgxpool.Pool) http.Handler {
    r := chi.NewRouter()
    r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
    r.Use(mid.CORS(cfg))

    userRepo := repository.NewUserRepo(db)
    sessRepo := repository.NewSessionRepo(db)
    authSvc := &service.AuthService{
        Users: userRepo, Sessions: sessRepo,
        AccessSecret: cfg.JWTAccessSecret, RefreshSecret: cfg.JWTRefreshSecret,
        AccessTTLMin: cfg.AccessTokenTTLMin, RefreshTTLD: cfg.RefreshTokenTTLD,
    }

    r.Mount("/v1", handlers.NewAPI(authSvc, cfg))
    return r
}
