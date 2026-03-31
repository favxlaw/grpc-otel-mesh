package main

import "os"

type Config struct {
	Port         string
	OTLPEndpoint string
	ServiceName  string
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
