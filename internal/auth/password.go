package auth

import (
    "crypto/rand"
    "crypto/subtle"
    "encoding/base64"
    "golang.org/x/crypto/argon2"
)

type HashedPassword struct { Hash, Salt string }

func HashPassword(plain string) (HashedPassword, error) {
    salt := make([]byte, 16)
    if _, err := rand.Read(salt); err != nil { return HashedPassword{}, err }
    sum := argon2.IDKey([]byte(plain), salt, 1, 64*1024, 4, 32)
    return HashedPassword{Hash: b64(sum), Salt: b64(salt)}, nil
}

func VerifyPassword(plain string, hp HashedPassword) bool {
    salt, _ := base64.RawStdEncoding.DecodeString(hp.Salt)
    sum := argon2.IDKey([]byte(plain), salt, 1, 64*1024, 4, 32)
    return subtle.ConstantTimeCompare(sum, mustB64(hp.Hash)) == 1
}

func b64(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }
func mustB64(s string) []byte { b, _ := base64.RawStdEncoding.DecodeString(s); return b }
