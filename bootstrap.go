package slog

import (
	"io"
	"log/slog"
	"os"
)

type Config struct {
	Level        slog.Level
	Writer       io.Writer
	SetAsDefault bool
}

func Bootstrap(config *Config) *slog.Logger {
	if config == nil {
		config = &Config{}
	}

	if config.Writer == nil {
		config.Writer = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level: config.Level,
	}

	handler := NewHandler(config.Writer, opts)

	logger := slog.New(handler)

	if config.SetAsDefault {
		slog.SetDefault(logger)
	}

	return logger
}

func BootstrapDefault() *slog.Logger {
	return Bootstrap(&Config{
		SetAsDefault: true,
	})
}

func BootstrapWithLevel(level slog.Level) *slog.Logger {
	return Bootstrap(&Config{
		Level: level,
	})
}
