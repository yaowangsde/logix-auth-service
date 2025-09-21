package models

type User struct {
    ID        string `db:"id" json:"id"`
    Email     string `db:"email" json:"email"`
    Password  string `db:"password" json:"-"`
    Salt      string `db:"salt" json:"-"`
    CreatedAt int64  `db:"created_at" json:"createdAt"`
    UpdatedAt int64  `db:"updated_at" json:"updatedAt"`
}
