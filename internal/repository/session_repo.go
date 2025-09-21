package repository

import (
    "context"
    "crypto/sha256"
    "encoding/base64"
    "time"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
    "logix-auth/internal/models"
)

type SessionRepo struct{ db *pgxpool.Pool }
func NewSessionRepo(db *pgxpool.Pool) *SessionRepo { return &SessionRepo{db: db} }

func (r *SessionRepo) Create(ctx context.Context, userID string, refreshToken string, expires time.Time) (models.Session, error) {
    s := models.Session{ID: uuid.NewString(), UserID: userID, TokenHash: hash(refreshToken), ExpiresAt: expires.Unix(), CreatedAt: time.Now().Unix()}
    _, err := r.db.Exec(ctx, `INSERT INTO sessions (id,user_id,token_hash,expires_at,created_at) VALUES ($1,$2,$3,$4,$5)`, s.ID, s.UserID, s.TokenHash, s.ExpiresAt, s.CreatedAt)
    return s, err
}

func (r *SessionRepo) DeleteByToken(ctx context.Context, token string) error {
    _, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, hash(token))
    return err
}

func (r *SessionRepo) FindValid(ctx context.Context, token string) (models.Session, error) {
    row := r.db.QueryRow(ctx, `SELECT id,user_id,token_hash,expires_at,created_at FROM sessions WHERE token_hash=$1 AND expires_at > EXTRACT(EPOCH FROM NOW())`, hash(token))
    var s models.Session
    err := row.Scan(&s.ID,&s.UserID,&s.TokenHash,&s.ExpiresAt,&s.CreatedAt)
    return s, err
}

func hash(s string) string { h := sha256.Sum256([]byte(s)); return base64.RawStdEncoding.EncodeToString(h[:]) }
