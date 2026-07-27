package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yourusername/transaction-api/internal/api"
	"github.com/yourusername/transaction-api/internal/store"
)

type TransactionOrderHandler struct {
	Store *store.Store
}

// CreateTransactionOrderProduct inserts a new transaction order product.
func (h *TransactionOrderHandler) CreateTransactionOrderProduct(ctx context.Context, req api.CreateTransactionOrderProductRequestObject) (api.CreateTransactionOrderProductResponseObject, error) {
	// Convert note to JSON bytes
	noteBytes, err := json.Marshal(req.Body.TbtopNote)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "Invalid note format")
	}

	// Insert into database
	result, err := h.Store.Queries.InsertTransactionOrderProduct(ctx, noteBytes)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Parse the JSON note for response
	var noteResponse interface{}
	if err := json.Unmarshal(result.TbtopNote, &noteResponse); err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, "Failed to process response")
	}

	return api.CreateTransactionOrderProduct201JSONResponse(
		api.TransactionOrderProductResponse{
			TbtopId:   &result.TbtopID,
			TbtopNote: &noteResponse,
		},
	), nil
}

// GetTransactionOrderProduct retrieves a transaction order product by ID.
func (h *TransactionOrderHandler) GetTransactionOrderProduct(ctx context.Context, req api.GetTransactionOrderProductRequestObject) (api.GetTransactionOrderProductResponseObject, error) {
	result, err := h.Store.Queries.GetTransactionOrderProduct(ctx, req.TbtopId)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, echo.NewHTTPError(http.StatusNotFound, "Transaction order product not found")
		}
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Parse the JSON note for response
	var noteResponse interface{}
	if err := json.Unmarshal(result.TbtopNote, &noteResponse); err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, "Failed to process response")
	}

	return api.GetTransactionOrderProduct200JSONResponse(
		api.TransactionOrderProductResponse{
			TbtopId:   &result.TbtopID,
			TbtopNote: &noteResponse,
		},
	), nil
}
