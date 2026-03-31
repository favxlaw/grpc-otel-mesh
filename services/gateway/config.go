package main

import "os"

type Config struct {
	Port             string
	OrderServiceAddr string
	OTLPEndpoint     string
	ServiceName      string
}

func loadConfig() Config {
	return Config{
		Port:             getEnv("GATEWAY_PORT", "8080"),
		OrderServiceAddr: getEnv("ORDER_SERVICE_ADDR", "localhost:50051"),
		OTLPEndpoint:     getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		ServiceName:      getEnv("OTEL_SERVICE_NAME", "gateway"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
