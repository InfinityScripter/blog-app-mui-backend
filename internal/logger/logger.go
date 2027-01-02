// Package logger creates the zap logger of the service.
package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
)

// New creates a logger that writes JSON lines to stdout. In development it writes plain text.
func New(options config.Logger) (*zap.Logger, error) {
	level, err := zapcore.ParseLevel(options.Level)
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}

	settings := zap.NewProductionConfig()
	if options.Development {
		settings = zap.NewDevelopmentConfig()
	}

	settings.Level = zap.NewAtomicLevelAt(level)
	settings.OutputPaths = []string{"stdout"}
	settings.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	settings.DisableStacktrace = true
	settings.Sampling = nil

	return settings.Build()
}
