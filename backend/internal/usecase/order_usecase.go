package usecase

import (
	"context"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type OrderUsecase struct {
	orderRepo     repository.OrderRepository
	inventoryRepo repository.InventoryRepository
}

func NewOrderUsecase(orderRepo repository.OrderRepository, inventoryRepo repository.InventoryRepository) *OrderUsecase {
	return &OrderUsecase{orderRepo: orderRepo, inventoryRepo: inventoryRepo}
}

func (uc *OrderUsecase) Create(ctx context.Context, order *entities.Order, items []entities.OrderItem) (int64, error) {
	return uc.orderRepo.Create(ctx, order, items)
}

func (uc *OrderUsecase) GetByID(ctx context.Context, id int64) (*entities.Order, []entities.OrderItem, error) {
	return uc.orderRepo.GetByID(ctx, id)
}
