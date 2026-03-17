package repository

import (
	"context"

	"pos/internal/domain/entities"
)

type ProductRepository interface {
	List(ctx context.Context) ([]entities.Product, error)
	GetByID(ctx context.Context, id int64) (*entities.Product, error)
	Create(ctx context.Context, product *entities.Product) (int64, error)
	Update(ctx context.Context, product *entities.Product) error
}
