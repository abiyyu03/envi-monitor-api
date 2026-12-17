// Package logger is the app-wide structured logger, built on log/slog.
//
// Call Init once at startup, after the .env file is loaded. Before Init,
// the helpers still work and use slog's default text output.
//
// Arguments after the message are key-value pairs:
//
//	logger.Error("failed to store sensor data", "error", err)
package logger

import (
	"log/slog"
	"os"
	"strings"
)

// Init sets the global logger from LOG_LEVEL (debug, info, warn, error; default info)
// and LOG_FORMAT (text or json; default text). It also routes the standard log
// package through the same handler, so third-party library logs share the format.
func Init() {
	opts := &slog.HandlerOptions{Level: parseLevel(os.Getenv("LOG_LEVEL"))}

	var handler slog.Handler
	if strings.EqualFold(os.Getenv("LOG_FORMAT"), "json") {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	slog.SetDefault(slog.New(handler))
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

// With returns a logger that adds the given key-value pairs to every entry,
// e.g. logger.With("component", "mqtt").
func With(args ...any) *slog.Logger {
	return slog.With(args...)
}

func Debug(msg string, args ...any) { slog.Debug(msg, args...) }
func Info(msg string, args ...any)  { slog.Info(msg, args...) }
func Warn(msg string, args ...any)  { slog.Warn(msg, args...) }
func Error(msg string, args ...any) { slog.Error(msg, args...) }

// Fatal logs at error level and exits with status 1.
func Fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}
