package logger

import (
	"log/slog"
	"os"
)

// New creates a new structured logger at the given level.
func New(level slog.Level) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: level,
	}
	handler := slog.NewTextHandler(os.Stderr, opts)
	return slog.New(handler)
}
