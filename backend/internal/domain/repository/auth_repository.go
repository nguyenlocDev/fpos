package repository

import "context"

import "pos/internal/domain/entities"

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*entities.User, error)
	CreateUser(ctx context.Context, user *entities.User) (int64, error)
}
