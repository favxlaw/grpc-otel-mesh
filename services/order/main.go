package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	inventorypb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/inventory"
	orderspb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/orders"
	userspb "github.com/mabdullahsari/grpc-otel-mesh/services/order/proto/users"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func main() {
	cfg := loadConfig()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	shutdown, err := InitTracer(cfg)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}

	invConn, err := newInventoryServiceConn(cfg.InventoryServiceAddr)
	if err != nil {
		log.Fatalf("connect to inventory-service: %v", err)
	}
	defer invConn.Close()

	userConn, err := newUserServiceConn(cfg.UserServiceAddr)
	if err != nil {
		log.Fatalf("connect to user-service: %v", err)
	}
	defer userConn.Close()

	invClient := inventorypb.NewInventoryServiceClient(invConn)
	userClient := userspb.NewUserServiceClient(userConn)

	grpcSrv := grpc.NewServer(
		grpc.UnaryInterceptor(otelgrpc.UnaryServerInterceptor()),
	)
	orderspb.RegisterOrderServiceServer(grpcSrv, newOrderServer(invClient, userClient))

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Printf("order-service listening on :%s", cfg.Port)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down order-service")

	grpcSrv.GracefulStop()

	ctx := context.Background()
	if err := shutdown(ctx); err != nil {
		log.Printf("tracer shutdown: %v", err)
	}
}
