package database

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidOrder  = errors.New("invalid order")
	ErrOrderNotFound = errors.New("order not found")
	ErrCancelled     = errors.New("order already cancelled")
)

type OrderStockError struct {
	SKU       string
	Available int
}

func (e *OrderStockError) Error() string {
	return "insufficient stock"
}

type SalesOrderItem struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type CreateSalesOrderInput struct {
	Customer string           `json:"customer"`
	Items    []SalesOrderItem `json:"items"`
}

type OrderItem struct {
	SKU       string `json:"sku"`
	Qty       int    `json:"qty"`
	UnitPrice int    `json:"unit_price"`
}

type SalesOrder struct {
	ID          int         `json:"id"`
	Customer    string      `json:"customer"`
	Status      string      `json:"status"`
	Total       int         `json:"total"`
	CreatedAt   time.Time   `json:"created_at"`
	CancelledAt *time.Time  `json:"cancelled_at"`
	Items       []OrderItem `json:"items"`
}

func CreateSalesOrder(
	ctx context.Context,
	pool *pgxpool.Pool,
	input CreateSalesOrderInput,
) (int, error) {
	customer := strings.TrimSpace(input.Customer)
	if customer == "" || len(input.Items) == 0 {
		return 0, fmt.Errorf(
			"%w: customer and items are required",
			ErrInvalidOrder,
		)
	}

	// Check SKU and quantity
	items := append([]SalesOrderItem(nil), input.Items...)
	seen := make(map[string]bool)
	for i := range items {
		items[i].SKU = strings.TrimSpace(items[i].SKU)
		if items[i].SKU == "" ||
			items[i].Qty <= 0 ||
			items[i].Qty > 2147483647 {
			return 0, fmt.Errorf(
				"%w: invalid SKU or quantity",
				ErrInvalidOrder,
			)
		}
		if seen[items[i].SKU] {
			return 0, fmt.Errorf(
				"%w: duplicate SKU %s",
				ErrInvalidOrder,
				items[i].SKU,
			)
		}
		seen[items[i].SKU] = true
	}

	// Lock products in the same order
	sort.Slice(items, func(i, j int) bool {
		return items[i].SKU < items[j].SKU
	})

	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	lines := make([]OrderItem, 0, len(items))
	var total int64

	// Get prices and check stock
	for _, item := range items {
		var price, stock int
		err := tx.QueryRow(
			ctx,
			`
			SELECT
				price,
				stock
			FROM products
			WHERE sku = $1
			  AND is_active = true
			FOR UPDATE
			`,
			item.SKU,
		).Scan(
			&price,
			&stock,
		)

		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf(
				"%w: unknown SKU %s",
				ErrInvalidOrder,
				item.SKU,
			)
		}
		if err != nil {
			return 0, err
		}
		if stock < item.Qty {
			return 0, &OrderStockError{
				SKU:       item.SKU,
				Available: stock,
			}
		}

		subtotal := int64(price) * int64(item.Qty)
		if subtotal > 2147483647-total {
			return 0, fmt.Errorf(
				"%w: total too large",
				ErrInvalidOrder,
			)
		}
		total += subtotal
		lines = append(lines, OrderItem{
			SKU:       item.SKU,
			Qty:       item.Qty,
			UnitPrice: price,
		})
	}

	// Save the order
	var orderID int
	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO sales_orders (
			customer,
			total
		)
		VALUES (
			$1,
			$2
		)
		RETURNING id
		`,
		customer,
		total,
	).Scan(&orderID)
	if err != nil {
		return 0, err
	}

	// Save items and update stock
	for _, item := range lines {
		_, err = tx.Exec(
			ctx,
			`
			INSERT INTO sales_order_items (
				order_id,
				sku,
				qty,
				unit_price
			)
			VALUES (
				$1,
				$2,
				$3,
				$4
			)
			`,
			orderID,
			item.SKU,
			item.Qty,
			item.UnitPrice,
		)
		if err != nil {
			return 0, err
		}

		var productID int
		err = tx.QueryRow(
			ctx,
			`
			UPDATE products
			SET stock = stock - $1
			WHERE sku = $2
			  AND stock >= $1
			RETURNING id
			`,
			item.Qty,
			item.SKU,
		).Scan(&productID)
		if err != nil {
			return 0, err
		}

		// Log stock going out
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
				'out',
				$2,
				$3
			)
			`,
			productID,
			item.Qty,
			fmt.Sprintf("Order #%d", orderID),
		)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return orderID, nil
}

func GetSalesOrderByID(
	ctx context.Context,
	pool *pgxpool.Pool,
	id int,
) (*SalesOrder, error) {
	var order SalesOrder

	// Find the order
	err := pool.QueryRow(
		ctx,
		`
		SELECT
			id,
			customer,
			status,
			total,
			created_at,
			cancelled_at
		FROM sales_orders
		WHERE id = $1
		`,
		id,
	).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}

	// Get order items
	rows, err := pool.Query(
		ctx,
		`
		SELECT
			sku,
			qty,
			unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id
		`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	order.Items = make([]OrderItem, 0)
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(
			&item.SKU,
			&item.Qty,
			&item.UnitPrice,
		); err != nil {
			return nil, err
		}
		order.Items = append(order.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &order, nil
}

func CancelSalesOrder(
	ctx context.Context,
	pool *pgxpool.Pool,
	id int,
) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Lock order to avoid double cancel
	var status string
	err = tx.QueryRow(
		ctx,
		`
		SELECT status
		FROM sales_orders
		WHERE id = $1
		FOR UPDATE
		`,
		id,
	).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}
	if status != "CREATED" {
		return ErrCancelled
	}

	// Read items before updating stock
	rows, err := tx.Query(
		ctx,
		`
		SELECT
			sku,
			qty
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY sku
		`,
		id,
	)
	if err != nil {
		return err
	}

	items := make([]SalesOrderItem, 0)
	for rows.Next() {
		var item SalesOrderItem
		if err := rows.Scan(
			&item.SKU,
			&item.Qty,
		); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("order has no items")
	}

	// Put the stock back
	for _, item := range items {
		var productID int
		err = tx.QueryRow(
			ctx,
			`
			UPDATE products
			SET stock = stock + $1
			WHERE sku = $2
			RETURNING id
			`,
			item.Qty,
			item.SKU,
		).Scan(&productID)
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
				'in',
				$2,
				$3
			)
			`,
			productID,
			item.Qty,
			fmt.Sprintf("Cancelled order #%d", id),
		)
		if err != nil {
			return err
		}
	}

	// Update the order status
	result, err := tx.Exec(
		ctx,
		`
		UPDATE sales_orders
		SET
			status = 'CANCELLED',
			cancelled_at = NOW()
		WHERE id = $1
		  AND status = 'CREATED'
		`,
		id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return ErrCancelled
	}
	return tx.Commit(ctx)
}
