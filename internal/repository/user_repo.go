package repository

import (
    "context"
    "time"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
    "logix-auth/internal/models"
)

type UserRepo struct{ db *pgxpool.Pool }
func NewUserRepo(db *pgxpool.Pool) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, email, hash, salt string) (models.User, error) {
    u := models.User{ID: uuid.NewString(), Email: email, Password: hash, Salt: salt, CreatedAt: time.Now().Unix(), UpdatedAt: time.Now().Unix()}
    _, err := r.db.Exec(ctx, `INSERT INTO users (id,email,password,salt,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6)`, u.ID, u.Email, u.Password, u.Salt, u.CreatedAt, u.UpdatedAt)
    return u, err
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (models.User, error) {
    row := r.db.QueryRow(ctx, `SELECT id,email,password,salt,created_at,updated_at FROM users WHERE email=$1`, email)
    var u models.User
    err := row.Scan(&u.ID,&u.Email,&u.Password,&u.Salt,&u.CreatedAt,&u.UpdatedAt)
    return u, err
}
