// Package config reads HomeDDNS settings from the Home Assistant options
// file and the environment, and validates them into a Config.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
)

// LoadOptions reads the Home Assistant add-on options file at path and
// returns its values keyed by setting name ("auth_password" becomes
// "AUTH_PASSWORD"). Problems are logged as warnings and yield no options,
// so the environment is used alone.
func LoadOptions(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			slog.Warn("cannot read Home Assistant options file, check its permissions", "path", path, "error", err)
		} else {
			slog.Warn("cannot read Home Assistant options file", "path", path, "error", err)
		}
		return nil
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var raw map[string]any
	err = decoder.Decode(&raw)
	if err == nil {
		// Only whitespace may follow the object.
		if _, next := decoder.Token(); next != io.EOF {
			err = errors.New("unexpected data after the JSON object")
		}
	}
	if err != nil {
		slog.Warn("invalid Home Assistant options file", "path", path, "error", err)
		return nil
	}

	options := make(map[string]string, len(raw))
	for key, value := range raw {
		name := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(key), " ", "_"))
		if name == "" {
			continue
		}
		text := optionText(value)
		options[name] = text
	}
	return options
}

// logOptions runs after the final level and format have been selected.
func logOptions(path string, options map[string]string) {
	for name, text := range options {
		slog.Debug("Home Assistant option", "name", name, "value", logging.Redact(name, text))
	}
	slog.Info("loaded Home Assistant options", "path", path, "count", len(options))
}

// optionText converts a JSON value to the text a setting would have in
// the environment.
func optionText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case json.Number:
		return v.String()
	default:
		encoded, _ := json.Marshal(v)
		return string(encoded)
	}
}

// NewSettings returns the settings lookup: a non-empty option wins over
// the environment, an empty or missing option falls through to it. A
// secret setting without a direct value is read from the file named by its
// <NAME>_FILE variant each time it is looked up.
func NewSettings(options map[string]string, getenv func(string) string) provider.Settings {
	direct := directLookup(options, getenv)
	return func(name string) string {
		if value := direct(name); value != "" {
			return value
		}
		if isSecretName(name) {
			if path := direct(fileSetting(name)); path != "" {
				// A file that fails here was checked at startup.
				if value, err := ReadSecretFile(path); err == nil {
					return value
				}
			}
		}
		return ""
	}
}

// directLookup reads a setting from the options, then the environment,
// without resolving file variants.
func directLookup(options map[string]string, getenv func(string) string) func(string) string {
	return func(name string) string {
		if value := options[name]; value != "" {
			return value
		}
		return getenv(name)
	}
}
