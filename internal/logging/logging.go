// Package logging configures the process-wide slog logger: text output,
// a level that can change after startup, and redaction of secret values.
package logging

import (
	"io"
	"log/slog"
	"strings"
)

var level = new(slog.LevelVar)

// Init makes a text logger writing to w the default slog logger. Its level
// is controlled by SetLevel and starts at info.
func Init(w io.Writer) {
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
}

// ParseLevel maps a LOG_LEVEL value to a level: debug, info, warn, warning
// and error (case-insensitive); "true" and "1" mean debug; anything else
// means info.
func ParseLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug", "true", "1":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// SetLevel sets the minimum level of the logger created by Init.
func SetLevel(value string) {
	level.Set(ParseLevel(value))
}

// sensitiveParts mark setting names whose values must never be logged.
var sensitiveParts = []string{"password", "secret", "key", "token", "hash", "customer_number"}

// IsSensitive reports whether a setting name looks like it holds a secret.
func IsSensitive(name string) bool {
	name = strings.ToLower(name)
	for _, part := range sensitiveParts {
		if strings.Contains(name, part) {
			return true
		}
	}
	return false
}

// Hidden is logged in place of a secret value.
const Hidden = "(hidden)"

// Redact returns value, or Hidden if name is sensitive.
func Redact(name, value string) string {
	if IsSensitive(name) {
		return Hidden
	}
	return value
}
