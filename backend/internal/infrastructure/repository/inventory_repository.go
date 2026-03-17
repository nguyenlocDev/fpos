package repository

import (
	"context"
	"database/sql"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type inventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) repository.InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) GetByProductID(ctx context.Context, productID int64) (*entities.Inventory, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, product_id, quantity, location FROM inventories WHERE product_id = $1`, productID)
	inv := &entities.Inventory{}
	if err := row.Scan(&inv.ID, &inv.ProductID, &inv.Quantity, &inv.Location); err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *inventoryRepository) Adjust(ctx context.Context, productID int64, delta int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE inventories SET quantity = quantity + $1 WHERE product_id = $2`, delta, productID)
	return err
}
