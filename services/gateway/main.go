package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	orderspb "github.com/mabdullahsari/grpc-otel-mesh/services/gateway/proto/orders"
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

	conn, err := newOrderServiceConn(cfg.OrderServiceAddr)
	if err != nil {
		log.Fatalf("connect to order-service: %v", err)
	}
	defer conn.Close()

	orderClient := orderspb.NewOrderServiceClient(conn)
	h := newHandler(orderClient)

	mux := http.NewServeMux()
	h.register(mux)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Printf("gateway listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down gateway")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("http shutdown: %v", err)
	}

	if err := shutdown(ctx); err != nil {
		log.Printf("tracer shutdown: %v", err)
	}
}
