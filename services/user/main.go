package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	userspb "github.com/mabdullahsari/grpc-otel-mesh/services/user/proto/users"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func main() {
	cfg := loadConfig()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	store := newUserStore(getEnv("INITIAL_USERS", ""))

	shutdown, err := InitTracer(cfg)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}

	grpcSrv := grpc.NewServer(
		grpc.UnaryInterceptor(otelgrpc.UnaryServerInterceptor()),
	)
	userspb.RegisterUserServiceServer(grpcSrv, newUserServer(store))

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Printf("user-service listening on :%s", cfg.Port)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down user-service")

	grpcSrv.GracefulStop()

	ctx := context.Background()
	if err := shutdown(ctx); err != nil {
		log.Printf("tracer shutdown: %v", err)
	}
}
