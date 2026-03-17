package repository

import (
	"context"
	"database/sql"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type authRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) repository.AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role FROM users WHERE email = $1`, email)
	user := &entities.User{}
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *authRepository) CreateUser(ctx context.Context, user *entities.User) (int64, error) {
	row := r.db.QueryRowContext(ctx, `INSERT INTO users (email, password_hash, role) VALUES ($1, $2, $3) RETURNING id`, user.Email, user.PasswordHash, user.Role)
	if err := row.Scan(&user.ID); err != nil {
		return 0, err
	}
	return user.ID, nil
}
