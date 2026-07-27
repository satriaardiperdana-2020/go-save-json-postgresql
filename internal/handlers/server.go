package handler

import (
	"context"

	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/api"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/store"
)

// Server implements the generated StrictServerInterface by delegating to specific handlers.
type Server struct {
	Store            *store.Store
	TransactionOrder *TransactionOrderHandler
}

// ---------- Transaction Order Products ----------
func (s *Server) CreateTransactionOrderProduct(ctx context.Context, req api.CreateTransactionOrderProductRequestObject) (api.CreateTransactionOrderProductResponseObject, error) {
	return s.TransactionOrder.CreateTransactionOrderProduct(ctx, req)
}

func (s *Server) GetTransactionOrderProduct(ctx context.Context, req api.GetTransactionOrderProductRequestObject) (api.GetTransactionOrderProductResponseObject, error) {
	return s.TransactionOrder.GetTransactionOrderProduct(ctx, req)
}
