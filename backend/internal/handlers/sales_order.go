package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stockflow/backend/internal/database"
)

type SalesOrderHandler struct {
	pool *pgxpool.Pool
}

func NewSalesOrderHandler(pool *pgxpool.Pool) *SalesOrderHandler {
	return &SalesOrderHandler{
		pool: pool,
	}
}

func writeOrderJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeOrderError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	writeOrderJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}

func (h *SalesOrderHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input database.CreateSalesOrderInput

	// Read request body
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		writeOrderError(
			w,
			http.StatusBadRequest,
			"INVALID_JSON",
			"invalid request body",
		)
		return
	}

	// Create order
	id, err := database.CreateSalesOrder(
		r.Context(),
		h.pool,
		input,
	)

	if errors.Is(err, database.ErrInvalidOrder) {
		writeOrderError(
			w,
			http.StatusBadRequest,
			"INVALID_ORDER",
			err.Error(),
		)
		return
	}

	// Check stock error
	var stockErr *database.OrderStockError

	if errors.As(err, &stockErr) {
		writeOrderJSON(
			w,
			http.StatusConflict,
			map[string]any{
				"error": map[string]any{
					"code":      "INSUFFICIENT_STOCK",
					"sku":       stockErr.SKU,
					"available": stockErr.Available,
				},
			},
		)
		return
	}

	if err != nil {
		writeOrderError(
			w,
			http.StatusInternalServerError,
			"SERVER_ERROR",
			"failed to create order",
		)
		return
	}

	// Get saved order
	order, err := database.GetSalesOrderByID(
		r.Context(),
		h.pool,
		id,
	)

	if err != nil {
		writeOrderError(
			w,
			http.StatusInternalServerError,
			"SERVER_ERROR",
			"failed to read order",
		)
		return
	}

	writeOrderJSON(
		w,
		http.StatusCreated,
		order,
	)
}

func (h *SalesOrderHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeOrderError(
			w,
			http.StatusBadRequest,
			"INVALID_ID",
			"invalid order ID",
		)
		return
	}

	// Find order
	order, err := database.GetSalesOrderByID(
		r.Context(),
		h.pool,
		id,
	)

	if errors.Is(err, database.ErrOrderNotFound) {
		writeOrderError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"order not found",
		)
		return
	}

	if err != nil {
		writeOrderError(
			w,
			http.StatusInternalServerError,
			"SERVER_ERROR",
			"failed to get order",
		)
		return
	}

	writeOrderJSON(
		w,
		http.StatusOK,
		order,
	)
}

func (h *SalesOrderHandler) Cancel(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeOrderError(
			w,
			http.StatusBadRequest,
			"INVALID_ID",
			"invalid order ID",
		)
		return
	}

	// Cancel order
	err = database.CancelSalesOrder(
		r.Context(),
		h.pool,
		id,
	)

	if errors.Is(err, database.ErrOrderNotFound) {
		writeOrderError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"order not found",
		)
		return
	}

	if errors.Is(err, database.ErrCancelled) {
		writeOrderError(
			w,
			http.StatusConflict,
			"ALREADY_CANCELLED",
			"order already cancelled",
		)
		return
	}

	if err != nil {
		writeOrderError(
			w,
			http.StatusInternalServerError,
			"SERVER_ERROR",
			"failed to cancel order",
		)
		return
	}

	writeOrderJSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "order cancelled",
		},
	)
}
