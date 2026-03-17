package repository

import (
	"context"

	"pos/internal/domain/entities"
)

type OrderRepository interface {
	Create(ctx context.Context, order *entities.Order, items []entities.OrderItem) (int64, error)
	GetByID(ctx context.Context, id int64) (*entities.Order, []entities.OrderItem, error)
}
