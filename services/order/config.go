package main

import (
	"fmt"
	"os"
)

type Config struct {
	Port                 string
	InventoryServiceAddr string
	UserServiceAddr      string
	OTLPEndpoint         string
	ServiceName          string
}

func (c Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("ORDER_PORT must not be empty")
	}
	if c.InventoryServiceAddr == "" {
		return fmt.Errorf("INVENTORY_SERVICE_ADDR must not be empty")
	}
	if c.UserServiceAddr == "" {
		return fmt.Errorf("USER_SERVICE_ADDR must not be empty")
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
