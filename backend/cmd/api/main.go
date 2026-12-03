package main

import (
	"context"
	"log"
	"net/http"

	"github.com/stockflow/backend/internal/database"
	"github.com/stockflow/backend/internal/handlers"
)

func main() {
	ctx := context.Background()

	// Connect database
	pool, err := database.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// Init handlers
	productHandler := handlers.NewProductHandler(pool)
	salesHandler := handlers.NewSalesOrderHandler(pool)

	// List and search products
	http.HandleFunc(
		"GET /api/products",
		productHandler.GetAll,
	)

	// Create product
	http.HandleFunc(
		"POST /api/products",
		productHandler.Create,
	)

	// Update product
	http.HandleFunc(
		"PUT /api/products/{id}",
		productHandler.Update,
	)

	// Delete product
	http.HandleFunc(
		"DELETE /api/products/{id}",
		productHandler.Delete,
	)

	// Stock in and out
	http.HandleFunc(
		"POST /api/products/{id}/stock",
		productHandler.AdjustStock,
	)

	// Stock movement history
	http.HandleFunc(
		"GET /api/products/{id}/movements",
		productHandler.GetMovements,
	)

	// Create sales order
	http.HandleFunc(
		"POST /api/orders",
		salesHandler.Create,
	)

	// Get sales order detail
	http.HandleFunc(
		"GET /api/orders/{id}",
		salesHandler.GetByID,
	)

	// Cancel sales order
	http.HandleFunc(
		"POST /api/orders/{id}/cancel",
		salesHandler.Cancel,
	)

	// Start server
	log.Println("running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
