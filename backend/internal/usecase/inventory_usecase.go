package usecase

import (
	"context"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type InventoryUsecase struct {
	inventoryRepo repository.InventoryRepository
}

func NewInventoryUsecase(inventoryRepo repository.InventoryRepository) *InventoryUsecase {
	return &InventoryUsecase{inventoryRepo: inventoryRepo}
}

func (uc *InventoryUsecase) GetByProductID(ctx context.Context, productID int64) (*entities.Inventory, error) {
	return uc.inventoryRepo.GetByProductID(ctx, productID)
}

func (uc *InventoryUsecase) Adjust(ctx context.Context, productID int64, delta int64) error {
	return uc.inventoryRepo.Adjust(ctx, productID, delta)
}
