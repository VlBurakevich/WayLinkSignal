package config

import (
	"log/slog"
	"os"
)

type Config struct {
	ServerPort string
	JWTSecret  string
}

func LoadConfig() *Config {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
		slog.Warn("WARNING: SERVER_PORT not set, using default %s", port)
	}

	return &Config{
		ServerPort: port,
	}
}
