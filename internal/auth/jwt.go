package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID string `json:"uid"`
    Email  string `json:"em"`
    jwt.RegisteredClaims
}

func NewAccessToken(secret string, uid, email string, ttlMin int) (string, error) {
    now := time.Now()
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
        UserID: uid,
        Email:  email,
        RegisteredClaims: jwt.RegisteredClaims{
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(ttlMin) * time.Minute)),
        },
    })
    return token.SignedString([]byte(secret))
}
