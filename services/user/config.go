package main

import (
	"fmt"
	"os"
)

type Config struct {
	Port         string
	OTLPEndpoint string
	ServiceName  string
}

func (c Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("USER_PORT must not be empty")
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
		Port:         getEnv("USER_PORT", "50053"),
		OTLPEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		ServiceName:  getEnv("OTEL_SERVICE_NAME", "user-service"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
