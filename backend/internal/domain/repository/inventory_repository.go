package repository

import (
	"context"

	"pos/internal/domain/entities"
)

type InventoryRepository interface {
	GetByProductID(ctx context.Context, productID int64) (*entities.Inventory, error)
	Adjust(ctx context.Context, productID int64, delta int64) error
}
