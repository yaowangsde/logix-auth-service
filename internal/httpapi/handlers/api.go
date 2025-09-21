package handlers

import (
    "encoding/json"
    "net/http"
    "time"
    "logix-auth/internal/service"
    "logix-auth/internal/util"
)

type API struct{
    auth *service.AuthService
    cfg  util.Config
}

func NewAPI(auth *service.AuthService, cfg util.Config) http.Handler {
    api := &API{auth: auth, cfg: cfg}
    mux := http.NewServeMux()

    mux.HandleFunc("/auth/register", api.handleRegister)
    mux.HandleFunc("/auth/login", api.handleLogin)
    mux.HandleFunc("/auth/refresh", api.handleRefresh)
    mux.HandleFunc("/auth/logout", api.handleLogout)
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200); _,_ = w.Write([]byte("ok")) })

    return mux
}

type registerReq struct{ Email string `json:"email"`; Password string `json:"password"` }
type loginReq struct{ Email string `json:"email"`; Password string `json:"password"` }
type tokenRes struct{ AccessToken string `json:"accessToken"`; ExpiresIn int `json:"expiresIn"` }
type meRes struct{ ID string `json:"id"`; Email string `json:"email"` }

func (a *API) handleRegister(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
    var req registerReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, err.Error(), 400); return }
    u, err := a.auth.Register(r.Context(), req.Email, req.Password)
    if err != nil { http.Error(w, err.Error(), 400); return }
    writeJSON(w, 201, meRes{ID: u.ID, Email: u.Email})
}

func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
    var req loginReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, err.Error(), 400); return }
    access, refresh, _, err := a.auth.Login(r.Context(), req.Email, req.Password)
    if err != nil { http.Error(w, "invalid credentials", 401); return }
    setRefreshCookie(w, a.cfg, refresh)
    writeJSON(w, 200, tokenRes{AccessToken: access, ExpiresIn: a.cfg.AccessTokenTTLMin*60})
}

func (a *API) handleRefresh(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
    rt, err := readRefreshCookie(r)
    if err != nil { http.Error(w, "missing refresh token", 401); return }
    access, err := a.auth.Refresh(r.Context(), rt)
    if err != nil { http.Error(w, "invalid refresh token", 401); return }
    writeJSON(w, 200, tokenRes{AccessToken: access, ExpiresIn: a.cfg.AccessTokenTTLMin*60})
}

func (a *API) handleLogout(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
    rt, err := readRefreshCookie(r)
    if err == nil { _ = a.auth.Logout(r.Context(), rt) }
    http.SetCookie(w, &http.Cookie{Name: "logix_refresh", Value: "", Path: "/", Domain: a.cfg.CookieDomain, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: time.Unix(0,0)})
    w.WriteHeader(204)
}

func writeJSON(w http.ResponseWriter, status int, v any) { w.Header().Set("Content-Type", "application/json"); w.WriteHeader(status); _ = json.NewEncoder(w).Encode(v) }

func setRefreshCookie(w http.ResponseWriter, cfg util.Config, value string) {
    http.SetCookie(w, &http.Cookie{Name: "logix_refresh", Value: value, Path: "/v1/auth", Domain: cfg.CookieDomain, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: time.Now().Add(time.Duration(cfg.RefreshTokenTTLD)*24*time.Hour)})
}

func readRefreshCookie(r *http.Request) (string, error) {
    c, err := r.Cookie("logix_refresh"); if err != nil { return "", err }; return c.Value, nil
}
