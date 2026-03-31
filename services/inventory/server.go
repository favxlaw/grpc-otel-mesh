package main

import (
	"context"

	inventorypb "github.com/mabdullahsari/grpc-otel-mesh/services/inventory/proto/inventory"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type inventoryServer struct {
	inventorypb.UnimplementedInventoryServiceServer
	store *inventoryStore
}

func newInventoryServer(store *inventoryStore) *inventoryServer {
	return &inventoryServer{store: store}
}

func (s *inventoryServer) CheckStock(ctx context.Context, req *inventorypb.CheckStockRequest) (*inventorypb.CheckStockResponse, error) {
	available, inStock, exists := s.store.checkStock(req.ItemId, req.Quantity)
	if !exists {
		return nil, status.Errorf(codes.NotFound, "item %s not found", req.ItemId)
	}

	return &inventorypb.CheckStockResponse{
		ItemId:    req.ItemId,
		Available: available,
		InStock:   inStock,
	}, nil
}

func (s *inventoryServer) ReserveStock(ctx context.Context, req *inventorypb.ReserveStockRequest) (*inventorypb.ReserveStockResponse, error) {
	reservationID, ok := s.store.reserveStock(req.ItemId, req.Quantity)
	if !ok {
		return nil, status.Errorf(codes.ResourceExhausted, "insufficient stock for item %s", req.ItemId)
	}

	return &inventorypb.ReserveStockResponse{
		Success:       true,
		ReservationId: reservationID,
		Message:       "stock reserved",
	}, nil
}
