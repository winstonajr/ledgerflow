package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	DatabaseURL     string
}

func Load() (Config, error) {
	readTimeout, err := parseDurationEnv("READ_TIMEOUT", "10s")
	if err != nil {
		return Config{}, err
	}

	writeTimeout, err := parseDurationEnv("WRITE_TIMEOUT", "10s")
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := parseDurationEnv("SHUTDOWN_TIMEOUT", "10s")
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:            getEnv("PORT", "8080"),
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		ShutdownTimeout: shutdownTimeout,
		DatabaseURL:     getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/ledgerflow"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDurationEnv(key, fallback string) (time.Duration, error) {
	d, err := time.ParseDuration(getEnv(key, fallback))
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("invalid duration value for %s: %v", key, d)
	}
	return d, nil
}
