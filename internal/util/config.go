package util

import (
    "os"
    "strconv"
    "strings"
)

type Config struct {
    Env               string
    Host              string
    Port              int
    DBURL             string
    DBRunMigrations   bool
    JWTAccessSecret   string
    JWTRefreshSecret  string
    AccessTokenTTLMin int
    RefreshTokenTTLD  int
    CookieDomain      string
    AllowOrigins      []string
}

func LoadConfig() Config {
    return Config{
        Env:               getEnv("APP_ENV", "dev"),
        Host:              getEnv("HOST", "0.0.0.0"),
        Port:              getEnvInt("PORT", 8080),
        DBURL:             getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/logix_auth?sslmode=disable"),
        DBRunMigrations:   getEnvBool("DB_RUN_MIGRATIONS", true),
        JWTAccessSecret:   mustEnv("JWT_ACCESS_SECRET"),
        JWTRefreshSecret:  mustEnv("JWT_REFRESH_SECRET"),
        AccessTokenTTLMin: getEnvInt("ACCESS_TTL_MIN", 15),
        RefreshTokenTTLD:  getEnvInt("REFRESH_TTL_DAYS", 14),
        CookieDomain:      getEnv("COOKIE_DOMAIN", "localhost"),
        AllowOrigins:      splitCSV(getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173")),
    }
}

func (c Config) HTTPAddress() string { return c.Host + ":" + strconv.Itoa(c.Port) }

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" { return v }
    return def
}

func mustEnv(key string) string {
    v := os.Getenv(key)
    if v == "" { panic("missing env: " + key) }
    return v
}

func getEnvInt(key string, def int) int {
    v := os.Getenv(key)
    if v == "" { return def }
    if i, err := strconv.Atoi(v); err == nil { return i }
    return def
}
func getEnvBool(key string, def bool) bool {
    v := os.Getenv(key)
    if v == "" { return def }
    switch strings.ToLower(v) {
    case "1","true","yes","y": return true
    case "0","false","no","n": return false
    default: return def
    }
}
func splitCSV(s string) []string {
    parts := strings.Split(s, ",")
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        p = strings.TrimSpace(p)
        if p != "" { out = append(out, p) }
    }
    return out
}
