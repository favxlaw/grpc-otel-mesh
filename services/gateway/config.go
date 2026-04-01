package main

import (
	"fmt"
	"os"
)

type Config struct {
	Port             string
	OrderServiceAddr string
	OTLPEndpoint     string
	ServiceName      string
}

func (c Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("GATEWAY_PORT must not be empty")
	}
	if c.OrderServiceAddr == "" {
		return fmt.Errorf("ORDER_SERVICE_ADDR must not be empty")
	}
	if c.OTLPEndpoint == "" {
		return fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT must not be empty")
	}
	if c.ServiceName == "" {
		return fmt.Errorf("OTEL_SERVICE_NAME must not be empty")
	}
	return nil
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
