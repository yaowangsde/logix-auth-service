package service

import (
    "context"
    "crypto/rand"
    "encoding/base64"
    "errors"
    "time"
    "logix-auth/internal/auth"
    "logix-auth/internal/models"
    "logix-auth/internal/repository"
)

type AuthService struct {
    Users    *repository.UserRepo
    Sessions *repository.SessionRepo
    AccessSecret  string
    RefreshSecret string
    AccessTTLMin  int
    RefreshTTLD   int
}

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
)

func (s *AuthService) Register(ctx context.Context, email, password string) (models.User, error) {
    hp, err := auth.HashPassword(password)
    if err != nil { return models.User{}, err }
    return s.Users.Create(ctx, email, hp.Hash, hp.Salt)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (access, refresh string, user models.User, err error) {
    u, err := s.Users.FindByEmail(ctx, email)
    if err != nil { return "", "", models.User{}, ErrInvalidCredentials }
    if !auth.VerifyPassword(password, auth.HashedPassword{Hash: u.Password, Salt: u.Salt}) {
        return "", "", models.User{}, ErrInvalidCredentials
    }
    access, err = auth.NewAccessToken(s.AccessSecret, u.ID, u.Email, s.AccessTTLMin)
    if err != nil { return "", "", models.User{}, err }
    refresh = newRefreshToken()
    expires := time.Now().Add(time.Duration(s.RefreshTTLD) * 24 * time.Hour)
    if _, err := s.Sessions.Create(ctx, u.ID, refresh, expires); err != nil { return "", "", models.User{}, err }
    return access, refresh, u, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, error) {
    sess, err := s.Sessions.FindValid(ctx, refreshToken)
    if err != nil { return "", ErrInvalidCredentials }
    return auth.NewAccessToken(s.AccessSecret, sess.UserID, "", s.AccessTTLMin)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
    return s.Sessions.DeleteByToken(ctx, refreshToken)
}

func newRefreshToken() string {
    b := make([]byte, 32)
    rand.Read(b)
    return base64.RawStdEncoding.EncodeToString(b)
}
