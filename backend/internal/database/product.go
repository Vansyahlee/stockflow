package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrProductHasHistory = errors.New("product has history")
)

type Product struct {
	ID             int        `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int        `json:"price"`
	Stock          int        `json:"stock"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

type CreateProductInput struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type UpdateProductInput struct {
	SKU      *string `json:"sku"`
	Name     *string `json:"name"`
	Price    *int    `json:"price"`
	IsActive *bool   `json:"is_active"`
}

// Create product
func CreateProduct(
	ctx context.Context,
	pool *pgxpool.Pool,
	input CreateProductInput,
) (*Product, error) {
	var product Product

	err := pool.QueryRow(
		ctx,
		`
		INSERT INTO products (
			sku,
			name,
			price
		)
		VALUES (
			$1,
			$2,
			$3
		)
		RETURNING
			id,
			sku,
			name,
			price,
			stock,
			is_active,
			created_at
		`,
		input.SKU,
		input.Name,
		input.Price,
	).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.IsActive,
		&product.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &product, nil
}

// Get products
func GetProducts(
	ctx context.Context,
	pool *pgxpool.Pool,
	page int,
	limit int,
	search string,
) ([]Product, int, error) {
	pattern := "%" + search + "%"
	offset := (page - 1) * limit
	var total int

	err := pool.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM products
		WHERE sku ILIKE $1
		   OR name ILIKE $1
		`,
		pattern,
	).Scan(&total)

	if err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(
		ctx,
		`
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			p.created_at,
			(
				SELECT MAX(m.created_at)
				FROM stock_movements m
				WHERE m.product_id = p.id
			) AS last_movement_at
		FROM products p
		WHERE p.sku ILIKE $1
		   OR p.name ILIKE $1
		ORDER BY p.id ASC
		LIMIT $2 OFFSET $3
		`,
		pattern,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := make([]Product, 0)

	for rows.Next() {
		var item Product

		err := rows.Scan(
			&item.ID,
			&item.SKU,
			&item.Name,
			&item.Price,
			&item.Stock,
			&item.IsActive,
			&item.CreatedAt,
			&item.LastMovementAt,
		)

		if err != nil {
			return nil, 0, err
		}

		products = append(products, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Update product
func UpdateProduct(
	ctx context.Context,
	pool *pgxpool.Pool,
	id int,
	input UpdateProductInput,
) (*Product, error) {
	var product Product

	err := pool.QueryRow(
		ctx,
		`
		UPDATE products
		SET
			sku = COALESCE($1, sku),
			name = COALESCE($2, name),
			price = COALESCE($3, price),
			is_active = COALESCE($4, is_active)
		WHERE id = $5
		RETURNING
			id,
			sku,
			name,
			price,
			stock,
			is_active,
			created_at
		`,
		input.SKU,
		input.Name,
		input.Price,
		input.IsActive,
		id,
	).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.IsActive,
		&product.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	return &product, nil
}

// Delete product
func DeleteProduct(
	ctx context.Context,
	pool *pgxpool.Pool,
	id int,
) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sku string

	err = tx.QueryRow(
		ctx,
		`
		SELECT sku
		FROM products
		WHERE id = $1
		FOR UPDATE
		`,
		id,
	).Scan(&sku)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProductNotFound
	}

	if err != nil {
		return err
	}

	var hasOrders bool

	err = tx.QueryRow(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM sales_order_items
			WHERE sku = $1
		)
		`,
		sku,
	).Scan(&hasOrders)

	if err != nil {
		return err
	}

	if hasOrders {
		return ErrProductHasHistory
	}

	_, err = tx.Exec(
		ctx,
		`
		DELETE FROM stock_movements
		WHERE product_id = $1
		`,
		id,
	)

	if err != nil {
		return err
	}

	result, err := tx.Exec(
		ctx,
		`
		DELETE FROM products
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() != 1 {
		return ErrProductNotFound
	}

	return tx.Commit(ctx)
}

type InputStockProduk struct {
	Type string `json:"type"`
	Qty  int    `json:"qty"`
	Note string `json:"note"`
}

type NotEnoughStockError struct {
	Available int
}

func (e *NotEnoughStockError) Error() string {
	return "not enough stock"
}

// Adjust product stock
func AdjustProductStock(
	ctx context.Context,
	pool *pgxpool.Pool,
	productID int,
	adjustment InputStockProduk,
) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStock int

	err = tx.QueryRow(
		ctx,
		`
		SELECT stock
		FROM products
		WHERE id = $1
		FOR UPDATE
		`,
		productID,
	).Scan(&currentStock)

	if err != nil {
		return err
	}

	stockNew := currentStock

	if adjustment.Type == "in" {
		stockNew += adjustment.Qty
	} else if adjustment.Type == "out" {
		if adjustment.Qty > currentStock {
			return &NotEnoughStockError{
				Available: currentStock,
			}
		}

		stockNew -= adjustment.Qty
	}

	_, err = tx.Exec(
		ctx,
		`
		UPDATE products
		SET stock = $1
		WHERE id = $2
		`,
		stockNew,
		productID,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		ctx,
		`
		INSERT INTO stock_movements (
			product_id,
			type,
			qty,
			note
		)
		VALUES (
			$1,
			$2,
			$3,
			$4
		)
		`,
		productID,
		adjustment.Type,
		adjustment.Qty,
		adjustment.Note,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type StockMovement struct {
	ID        int       `json:"id"`
	ProductID int       `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int       `json:"qty"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// Get stock history
func GetStockMovements(
	ctx context.Context,
	pool *pgxpool.Pool,
	productID int,
) ([]StockMovement, error) {
	rows, err := pool.Query(
		ctx,
		`
		SELECT
			id,
			product_id,
			type,
			qty,
			COALESCE(note, ''),
			created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC
		`,
		productID,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movements := make([]StockMovement, 0)

	for rows.Next() {
		var item StockMovement

		err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Type,
			&item.Qty,
			&item.Note,
			&item.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		movements = append(movements, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movements, nil
}
