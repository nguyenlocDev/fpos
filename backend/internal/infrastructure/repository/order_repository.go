package repository

import (
	"context"
	"database/sql"

	"pos/internal/domain/entities"
	"pos/internal/domain/repository"
)

type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) repository.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *entities.Order, items []entities.OrderItem) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `INSERT INTO orders (code, status, total, created_by) VALUES ($1, $2, $3, $4) RETURNING id`, order.Code, order.Status, order.Total, order.CreatedBy)
	if err := row.Scan(&order.ID); err != nil {
		return 0, err
	}

	for _, item := range items {
		_, err := tx.ExecContext(ctx, `INSERT INTO order_items (order_id, product_id, quantity, price) VALUES ($1, $2, $3, $4)`, order.ID, item.ProductID, item.Quantity, item.Price)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return order.ID, nil
}

func (r *orderRepository) GetByID(ctx context.Context, id int64) (*entities.Order, []entities.OrderItem, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, code, status, total, created_by FROM orders WHERE id = $1`, id)
	order := &entities.Order{}
	if err := row.Scan(&order.ID, &order.Code, &order.Status, &order.Total, &order.CreatedBy); err != nil {
		return nil, nil, err
	}

	rows, err := r.db.QueryContext(ctx, `SELECT id, order_id, product_id, quantity, price FROM order_items WHERE order_id = $1`, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var items []entities.OrderItem
	for rows.Next() {
		var item entities.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price); err != nil {
			return nil, nil, err
		}
		items = append(items, item)
	}

	return order, items, rows.Err()
}
