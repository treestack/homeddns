// Package logging configures the process-wide slog logger: text output,
// a level that can change after startup, and redaction of secret values.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	level              = new(slog.LevelVar)
	output   io.Writer = os.Stdout
	outputMu sync.Mutex
)

// Init configures the destination and selects the default output format.
func Init(w io.Writer) {
	outputMu.Lock()
	defer outputMu.Unlock()
	output = w
	setFormat("auto")
}

// Terminal reports whether w is a terminal rather than a pipe or file.
func Terminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}

// ColorEnabled respects the conventional NO_COLOR and TERM settings.
func ColorEnabled(w io.Writer) bool {
	return Terminal(w) && os.Getenv("NO_COLOR") == ""
}

// SetFormat selects auto, pretty, text or json without changing the level.
func SetFormat(value string) error {
	outputMu.Lock()
	defer outputMu.Unlock()
	return setFormat(value)
}

func setFormat(value string) error {
	format := strings.ToLower(strings.TrimSpace(value))
	if format == "" || format == "auto" {
		format = "text"
		if Terminal(output) {
			format = "pretty"
		}
	}
	options := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	switch format {
	case "text":
		handler = slog.NewTextHandler(output, options)
	case "json":
		handler = slog.NewJSONHandler(output, options)
	case "pretty":
		options.ReplaceAttr = func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) == 0 && attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
				return slog.String(slog.TimeKey, attr.Value.Time().Format(time.TimeOnly))
			}
			return attr
		}
		handler = slog.NewTextHandler(prettyWriter{output, ColorEnabled(output)}, options)
	default:
		return fmt.Errorf("invalid LOG_FORMAT %q: use auto, pretty, text or json", value)
	}
	slog.SetDefault(slog.New(handler))
	return nil
}

// prettyWriter formats the built-in TextHandler's time, level and message
// prefix. The remaining key/value fields retain slog's escaping and ordering.
// A single write per record keeps concurrent log messages intact.
type prettyWriter struct {
	output io.Writer
	color  bool
}

func (w prettyWriter) Write(p []byte) (int, error) {
	line := string(p)
	stamp, rest, ok := strings.Cut(line, " level=")
	severity, rest, hasMessage := strings.Cut(rest, " msg=")
	if !ok || !hasMessage || !strings.HasPrefix(stamp, "time=") {
		return w.output.Write(p)
	}
	message, fields, _ := strings.Cut(rest, " ")
	if strings.HasPrefix(rest, "\"") {
		quoted, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return w.output.Write(p)
		}
		message = quoted
		fields = strings.TrimPrefix(rest[len(quoted):], " ")
		// Keep the handler's escaped representation of control characters.
		message = quoted[1 : len(quoted)-1]
	}
	message = strings.TrimSuffix(message, "\n")
	fields = strings.TrimSuffix(fields, "\n")
	label := fmt.Sprintf("%-5s", severity)
	if w.color {
		color := map[string]string{"DEBUG": "36", "INFO": "32", "WARN": "33", "ERROR": "31"}[severity]
		if color != "" {
			label = "\x1b[" + color + "m" + label + "\x1b[0m"
		}
	}
	formatted := fmt.Sprintf("%s  %s  %s", strings.TrimPrefix(stamp, "time="), label, message)
	if fields != "" {
		formatted += "  " + fields
	}
	_, err := io.WriteString(w.output, formatted+"\n")
	if err != nil {
		return 0, err
	}
	return len(p), nil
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
	if name == "clients" { // the add-on's client list holds plain passwords
		return true
	}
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
