package usecase

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthUsecase struct {
	authRepo repository.AuthRepository
}

func NewAuthUsecase(authRepo repository.AuthRepository) *AuthUsecase {
	return &AuthUsecase{authRepo: authRepo}
}

func (uc *AuthUsecase) Register(ctx context.Context, email, password, role string) (int64, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	user := &entities.User{Email: email, PasswordHash: string(hashed), Role: role}
	return uc.authRepo.CreateUser(ctx, user)
}

func (uc *AuthUsecase) Login(ctx context.Context, email, password string) (*entities.User, error) {
	user, err := uc.authRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return user, nil
}
