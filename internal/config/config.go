package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App        AppConfig
	HTTP       HTTPConfig
	Auth       AuthConfig
	Database   DatabaseConfig
	Migrations MigrationConfig
}

type AppConfig struct {
	Name        string
	Environment string
}

type HTTPConfig struct {
	Address         string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type AuthConfig struct {
	JWTSecret string
	TokenTTL  time.Duration
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	StartupTimeout  time.Duration
	RetryInterval   time.Duration
}

type MigrationConfig struct {
	Dir string
}

func Load() (Config, error) {
	httpPort := getEnv("HTTP_PORT", "8080")

	maxConns, err := int32FromEnv("DATABASE_MAX_CONNS", 10)
	if err != nil {
		return Config{}, err
	}

	minConns, err := int32FromEnv("DATABASE_MIN_CONNS", 2)
	if err != nil {
		return Config{}, err
	}

	maxConnLifetime, err := durationFromEnv("DATABASE_MAX_CONN_LIFETIME", 30*time.Minute)
	if err != nil {
		return Config{}, err
	}

	startupTimeout, err := durationFromEnv("DATABASE_STARTUP_TIMEOUT", time.Minute)
	if err != nil {
		return Config{}, err
	}

	retryInterval, err := durationFromEnv("DATABASE_RETRY_INTERVAL", 2*time.Second)
	if err != nil {
		return Config{}, err
	}

	readTimeout, err := durationFromEnv("HTTP_READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}

	writeTimeout, err := durationFromEnv("HTTP_WRITE_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	idleTimeout, err := durationFromEnv("HTTP_IDLE_TIMEOUT", 30*time.Second)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := durationFromEnv("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	tokenTTL, err := durationFromEnv("AUTH_TOKEN_TTL", 24*time.Hour)
	if err != nil {
		return Config{}, err
	}

	return Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "wishlist-api"),
			Environment: getEnv("APP_ENV", "local"),
		},
		HTTP: HTTPConfig{
			Address:         ":" + httpPort,
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			IdleTimeout:     idleTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		Auth: AuthConfig{
			JWTSecret: getEnv("AUTH_JWT_SECRET", "super-secret-change-me"),
			TokenTTL:  tokenTTL,
		},
		Database: DatabaseConfig{
			URL:             getEnv("DATABASE_URL", "postgres://wishlist:wishlist@db:5432/wishlist?sslmode=disable"),
			MaxConns:        maxConns,
			MinConns:        minConns,
			MaxConnLifetime: maxConnLifetime,
			StartupTimeout:  startupTimeout,
			RetryInterval:   retryInterval,
		},
		Migrations: MigrationConfig{
			Dir: getEnv("MIGRATIONS_DIR", "./migrations"),
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

func int32FromEnv(key string, fallback int32) (int32, error) {
	raw := getEnv(key, strconv.FormatInt(int64(fallback), 10))
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return int32(value), nil
}

func durationFromEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := getEnv(key, fallback.String())
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return value, nil
}
