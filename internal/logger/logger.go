package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/xinlonghe2512/codec-lens/internal/util/env"
)

type Config struct {
	Level  string // "debug", "info", "warn", "error"
	Format string // "text", "json"
}

type Logger struct {
	*slog.Logger
}

func NewLogger() *Logger {
	cfg := Config{
		Level:  env.GetString("LOG_LEVEL", "info"),
		Format: env.GetString("LOG_FORMAT", "text"),
	}

	return NewWithWriter(os.Stdout, cfg)
}

func NewWithWriter(w io.Writer, cfg Config) *Logger {
	if w == nil {
		w = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	}

	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(cfg.Format)) {
	case "json":
		handler = slog.NewJSONHandler(w, opts)
	default:
		handler = slog.NewTextHandler(w, opts)
	}

	return &Logger{
		Logger: slog.New(handler),
	}
}

func (l *Logger) With(args ...any) *Logger {
	if l == nil || l.Logger == nil {
		return &Logger{Logger: slog.Default().With(args...)}
	}
	return &Logger{Logger: l.Logger.With(args...)}
}

func (l *Logger) WithGroup(name string) *Logger {
	if l == nil || l.Logger == nil {
		return &Logger{Logger: slog.Default().WithGroup(name)}
	}
	return &Logger{Logger: l.Logger.WithGroup(name)}
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
