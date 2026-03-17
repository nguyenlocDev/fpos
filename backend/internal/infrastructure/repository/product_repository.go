package repository

import (
	"context"
	"database/sql"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) repository.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) List(ctx context.Context) ([]entities.Product, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, sku, type, price, is_active FROM products ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []entities.Product
	for rows.Next() {
		var p entities.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.SKU, &p.Type, &p.Price, &p.IsActive); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *productRepository) GetByID(ctx context.Context, id int64) (*entities.Product, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, name, sku, type, price, is_active FROM products WHERE id = $1`, id)
	var p entities.Product
	if err := row.Scan(&p.ID, &p.Name, &p.SKU, &p.Type, &p.Price, &p.IsActive); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepository) Create(ctx context.Context, product *entities.Product) (int64, error) {
	row := r.db.QueryRowContext(ctx, `INSERT INTO products (name, sku, type, price, is_active) VALUES ($1, $2, $3, $4, $5) RETURNING id`, product.Name, product.SKU, product.Type, product.Price, product.IsActive)
	if err := row.Scan(&product.ID); err != nil {
		return 0, err
	}
	return product.ID, nil
}

func (r *productRepository) Update(ctx context.Context, product *entities.Product) error {
	_, err := r.db.ExecContext(ctx, `UPDATE products SET name = $1, sku = $2, type = $3, price = $4, is_active = $5 WHERE id = $6`, product.Name, product.SKU, product.Type, product.Price, product.IsActive, product.ID)
	return err
}
