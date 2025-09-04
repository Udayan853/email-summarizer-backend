package config

import (
	"os"
	"log/slog"
)

type Config struct{
	GAPI_KEY string
	HOST_BIND_ADDR string
	Logger *slog.Logger
}

func Load() *Config{
	return &Config{
		GAPI_KEY: os.Getenv("GAPI_KEY"),
		HOST_BIND_ADDR: os.Getenv("HOST_BIND_ADDR"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})),
	}
}
