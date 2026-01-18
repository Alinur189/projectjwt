package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
}

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, email, hash string) (int64, error) {
	var id int64
	q := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`
	err := r.db.QueryRow(ctx, q, email, hash).Scan(&id)
	return id, err
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (User, error) {
	var u User
	q := `SELECT id, email, password_hash FROM users WHERE email=$1`
	err := r.db.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash)
	return u, err
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (User, error) {
	var u User
	q := `SELECT id, email FROM users WHERE id=$1`
	err := r.db.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email)
	return u, err
}
