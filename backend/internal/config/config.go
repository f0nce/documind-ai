package config

import (
	"os"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	NATSURL     string
	MinIO       MinIOConfig
	JWTSecret   string
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
	AIWorkerURL string
}

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

func Load() Config {
	accessTTL, _ := time.ParseDuration(env("JWT_ACCESS_TTL", "15m"))
	refreshTTL, _ := time.ParseDuration(env("JWT_REFRESH_TTL", "168h"))
	return Config{
		Port:        env("PORT", "8080"),
		DatabaseURL: "postgres://" + env("POSTGRES_USER", "postgres") + ":" + env("POSTGRES_PASSWORD", "postgres") + "@" + env("POSTGRES_HOST", "localhost") + ":" + env("POSTGRES_PORT", "5432") + "/" + env("POSTGRES_DB", "documind") + "?sslmode=disable",
		NATSURL:     env("NATS_URL", "nats://localhost:4222"),
		MinIO: MinIOConfig{
			Endpoint:  env("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: env("MINIO_ACCESS_KEY", "minioadmin"),
			SecretKey: env("MINIO_SECRET_KEY", "minioadmin"),
			Bucket:    env("MINIO_BUCKET", "documents"),
			UseSSL:    env("MINIO_USE_SSL", "false") == "true",
		},
		JWTSecret:   env("JWT_SECRET", "change_me"),
		AccessTTL:   accessTTL,
		RefreshTTL:  refreshTTL,
		AIWorkerURL: env("AI_WORKER_URL", "http://localhost:8000"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
