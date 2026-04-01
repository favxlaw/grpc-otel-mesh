package main

import (
	"context"
	"sync"

	"github.com/google/uuid"
	inventorypb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/inventory"
	orderspb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/orders"
	userspb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/users"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type orderRecord struct {
	OrderID  string
	UserID   string
	ItemID   string
	Quantity int32
	Status   string
}

type orderServer struct {
	orderspb.UnimplementedOrderServiceServer

	inventoryClient inventorypb.InventoryServiceClient
	userClient      userspb.UserServiceClient

	mu     sync.RWMutex
	orders map[string]*orderRecord
}

func newOrderServer(
	inventoryClient inventorypb.InventoryServiceClient,
	userClient userspb.UserServiceClient,
) *orderServer {
	return &orderServer{
		inventoryClient: inventoryClient,
		userClient:      userClient,
		orders:          make(map[string]*orderRecord),
	}
}

func (s *orderServer) CreateOrder(ctx context.Context, req *orderspb.CreateOrderRequest) (*orderspb.CreateOrderResponse, error) {
	if req.UserId == "" || req.ItemId == "" || req.Quantity <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id, item_id, and quantity > 0 are required")
	}

	var (
		userResp  *userspb.ValidateUserResponse
		stockResp *inventorypb.CheckStockResponse
	)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		resp, err := s.userClient.ValidateUser(gctx, &userspb.ValidateUserRequest{UserId: req.UserId})
		if err != nil {
			return err
		}
		userResp = resp
		return nil
	})

	g.Go(func() error {
		resp, err := s.inventoryClient.CheckStock(gctx, &inventorypb.CheckStockRequest{
			ItemId:   req.ItemId,
			Quantity: req.Quantity,
		})
		if err != nil {
			return err
		}
		stockResp = resp
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, internalErr("upstream check", err)
	}

	if !userResp.Valid {
		return nil, status.Errorf(codes.FailedPrecondition, "user validation failed: %s", userResp.Message)
	}

	if !stockResp.InStock {
		return nil, status.Errorf(codes.FailedPrecondition, "insufficient stock for item %s", req.ItemId)
	}

	orderID := uuid.New().String()

	_, err := s.inventoryClient.ReserveStock(ctx, &inventorypb.ReserveStockRequest{
		ItemId:   req.ItemId,
		Quantity: req.Quantity,
		OrderId:  orderID,
	})
	if err != nil {
		return nil, internalErr("reserve stock", err)
	}

	s.mu.Lock()
	s.orders[orderID] = &orderRecord{
		OrderID:  orderID,
		UserID:   req.UserId,
		ItemID:   req.ItemId,
		Quantity: req.Quantity,
		Status:   "confirmed",
	}
	s.mu.Unlock()

	return &orderspb.CreateOrderResponse{
		OrderId: orderID,
		Status:  "confirmed",
		Message: "order created successfully",
	}, nil
}

func internalErr(op string, err error) error {
	return status.Errorf(codes.Internal, "%s: %v", op, err)
}

func (s *orderServer) GetOrder(ctx context.Context, req *orderspb.GetOrderRequest) (*orderspb.GetOrderResponse, error) {
	s.mu.RLock()
	rec, ok := s.orders[req.OrderId]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "order %s not found", req.OrderId)
	}

	return &orderspb.GetOrderResponse{
		OrderId:  rec.OrderID,
		UserId:   rec.UserID,
		ItemId:   rec.ItemID,
		Quantity: rec.Quantity,
		Status:   rec.Status,
	}, nil
}
