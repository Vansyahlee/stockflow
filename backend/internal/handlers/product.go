package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stockflow/backend/internal/database"
)

type ProductHandler struct {
	pool *pgxpool.Pool
}

// Set up product handler
func NewProductHandler(pool *pgxpool.Pool) *ProductHandler {
	return &ProductHandler{pool: pool}
}

// Send JSON error
func productError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}

// List and search products
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Read URL parameters
	pageValue := r.URL.Query().Get("page")
	limitValue := r.URL.Query().Get("limit")
	searchValue := strings.TrimSpace(r.URL.Query().Get("search"))

	// Convert page and limit
	page, pageErr := strconv.Atoi(pageValue)
	limit, limitErr := strconv.Atoi(limitValue)

	// Check page number
	if pageValue == "" {
		page = 1
	} else if pageErr != nil || page < 1 {
		productError(w, 400, "INVALID_PAGE", "invalid page")
		return
	}

	// Check page limit
	if limitValue == "" {
		limit = 4
	} else if limitErr != nil || limit < 1 || limit > 5 {
		productError(w, 400, "INVALID_LIMIT", "limit must be between 1 and 5")
		return
	}

	// Get products from database
	products, total, err := database.GetProducts(
		r.Context(), h.pool, page, limit, searchValue,
	)
	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to retrieve products")
		return
	}

	// Send products with pagination
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"data":  products,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

// Add a new product
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input database.CreateProductInput

	// Read JSON body
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		productError(w, 400, "INVALID_JSON", "invalid request body")
		return
	}

	// Check product data
	input.SKU = strings.TrimSpace(input.SKU)
	input.Name = strings.TrimSpace(input.Name)

	if input.SKU == "" || input.Name == "" || input.Price < 0 || input.Price > 2147483647 {
		productError(w, 400, "INVALID_PRODUCT", "SKU, name, and valid price are required")
		return
	}

	// Save new product
	product, err := database.CreateProduct(r.Context(), h.pool, input)

	// Check duplicate SKU
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		productError(w, 409, "DUPLICATE_SKU", "SKU already exists")
		return
	}

	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to create product")
		return
	}

	// Return created product
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

// Update product details
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {

	// Read product ID
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		productError(w, 400, "INVALID_ID", "invalid product ID")
		return
	}

	// Read update data
	var input database.UpdateProductInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		productError(w, 400, "INVALID_JSON", "invalid request body")
		return
	}

	// Check empty request
	if input.SKU == nil && input.Name == nil && input.Price == nil && input.IsActive == nil {
		productError(w, 400, "INVALID_PRODUCT", "nothing to update")
		return
	}

	// Check new SKU
	if input.SKU != nil {
		value := strings.TrimSpace(*input.SKU)
		if value == "" {
			productError(w, 400, "INVALID_PRODUCT", "SKU cannot be empty")
			return
		}
		input.SKU = &value
	}

	// Check product name
	if input.Name != nil {
		value := strings.TrimSpace(*input.Name)
		if value == "" {
			productError(w, 400, "INVALID_PRODUCT", "name cannot be empty")
			return
		}
		input.Name = &value
	}

	// Check product price
	if input.Price != nil && (*input.Price < 0 || *input.Price > 2147483647) {
		productError(w, 400, "INVALID_PRODUCT", "invalid price")
		return
	}

	// Save product changes
	product, err := database.UpdateProduct(r.Context(), h.pool, id, input)

	if errors.Is(err, database.ErrProductNotFound) {
		productError(w, 404, "NOT_FOUND", "product not found")
		return
	}

	// Handle database conflicts
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			productError(w, 409, "DUPLICATE_SKU", "SKU already exists")
			return
		}

		if pgErr.Code == "23503" {
			productError(w, 409, "PRODUCT_HAS_HISTORY", "SKU is used in an order")
			return
		}
	}

	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to update product")
		return
	}

	// Return updated product
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

// Delete product
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {

	// Read product ID
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		productError(w, 400, "INVALID_ID", "invalid product ID")
		return
	}

	// Delete from database
	err = database.DeleteProduct(r.Context(), h.pool, id)

	if errors.Is(err, database.ErrProductNotFound) {
		productError(w, 404, "NOT_FOUND", "product not found")
		return
	}

	// Keep products with history
	if errors.Is(err, database.ErrProductHasHistory) {
		productError(w, 409, "PRODUCT_HAS_HISTORY", "product has history")
		return
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		productError(w, 409, "PRODUCT_HAS_HISTORY", "product has history")
		return
	}

	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to delete product")
		return
	}

	// No content after delete
	w.WriteHeader(http.StatusNoContent)
}

// Adjust product stock
func (h *ProductHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {

	// Read product ID
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		productError(w, 400, "INVALID_ID", "invalid product ID")
		return
	}

	// Read stock adjustment
	var input database.InputStockProduk
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		productError(w, 400, "INVALID_JSON", "invalid request body")
		return
	}

	// Check movement type
	if input.Type != "in" && input.Type != "out" {
		productError(w, 400, "INVALID_TYPE", "type must be in or out")
		return
	}

	// Check quantity
	if input.Qty <= 0 || input.Qty > 2147483647 {
		productError(w, 400, "INVALID_QTY", "quantity must be positive")
		return
	}

	// Update stock in database
	err = database.AdjustProductStock(r.Context(), h.pool, id, input)

	if errors.Is(err, pgx.ErrNoRows) {
		productError(w, 404, "NOT_FOUND", "product not found")
		return
	}

	// Check insufficient stock
	var stockErr *database.NotEnoughStockError
	if errors.As(err, &stockErr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)

		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":      "INSUFFICIENT_STOCK",
				"available": stockErr.Available,
			},
		})
		return
	}

	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to update stock")
		return
	}

	// Stock updated
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Stock updated successfully",
	})
}

// Get stock movement history
func (h *ProductHandler) GetMovements(w http.ResponseWriter, r *http.Request) {

	// Read product ID
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		productError(w, 400, "INVALID_ID", "invalid product ID")
		return
	}

	// Get movements from database
	movements, err := database.GetStockMovements(r.Context(), h.pool, id)
	if err != nil {
		productError(w, 500, "SERVER_ERROR", "failed to get movements")
		return
	}

	// Return movement history
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"data": movements,
	})
}
