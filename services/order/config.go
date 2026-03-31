package main

import "os"

type Config struct {
	Port                 string
	InventoryServiceAddr string
	UserServiceAddr      string
	OTLPEndpoint         string
	ServiceName          string
}

func loadConfig() Config {
	return Config{
		Port:                 getEnv("ORDER_PORT", "50051"),
		InventoryServiceAddr: getEnv("INVENTORY_SERVICE_ADDR", "localhost:50052"),
		UserServiceAddr:      getEnv("USER_SERVICE_ADDR", "localhost:50053"),
		OTLPEndpoint:         getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		ServiceName:          getEnv("OTEL_SERVICE_NAME", "order-service"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
