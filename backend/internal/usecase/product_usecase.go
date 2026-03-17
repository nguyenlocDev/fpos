package usecase

import (
	"context"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type ProductUsecase struct {
	productRepo repository.ProductRepository
}

func NewProductUsecase(productRepo repository.ProductRepository) *ProductUsecase {
	return &ProductUsecase{productRepo: productRepo}
}

func (uc *ProductUsecase) List(ctx context.Context) ([]entities.Product, error) {
	return uc.productRepo.List(ctx)
}

func (uc *ProductUsecase) GetByID(ctx context.Context, id int64) (*entities.Product, error) {
	return uc.productRepo.GetByID(ctx, id)
}

func (uc *ProductUsecase) Create(ctx context.Context, product *entities.Product) (int64, error) {
	return uc.productRepo.Create(ctx, product)
}

func (uc *ProductUsecase) Update(ctx context.Context, product *entities.Product) error {
	return uc.productRepo.Update(ctx, product)
}
