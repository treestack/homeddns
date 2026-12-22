package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"debug":   slog.LevelDebug,
		"DEBUG":   slog.LevelDebug,
		"true":    slog.LevelDebug,
		"1":       slog.LevelDebug,
		"info":    slog.LevelInfo,
		"warn":    slog.LevelWarn,
		"WARN":    slog.LevelWarn,
		"warning": slog.LevelWarn,
		"error":   slog.LevelError,
		" error ": slog.LevelError,
		"":        slog.LevelInfo,
		"verbose": slog.LevelInfo,
	}
	for value, want := range tests {
		if got := ParseLevel(value); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", value, got, want)
		}
	}
}

func TestLevelFiltering(t *testing.T) {
	var buffer bytes.Buffer
	Init(&buffer)
	t.Cleanup(func() { SetLevel("info") })

	SetLevel("WARN")
	slog.Debug("debug message")
	slog.Info("info message")
	slog.Warn("warn message")

	out := buffer.String()
	if strings.Contains(out, "debug message") || strings.Contains(out, "info message") {
		t.Errorf("messages below warn were written:\n%s", out)
	}
	if !strings.Contains(out, "warn message") || !strings.Contains(out, "level=WARN") || !strings.Contains(out, "time=") {
		t.Errorf("warn message missing or without time/level:\n%s", out)
	}

	buffer.Reset()
	SetLevel("1")
	slog.Debug("now visible")
	if !strings.Contains(buffer.String(), "now visible") {
		t.Errorf("debug message not written at level 1")
	}
}

func TestRedact(t *testing.T) {
	tests := []struct {
		name   string
		hidden bool
	}{
		{"auth_password", true},
		{"NETCUP_API_PASSWORD", true},
		{"netcup_api_key", true},
		{"aws_secret_access_key", true},
		{"aws_access_key_id", true},
		{"api_token", true},
		{"password_hash", true},
		{"netcup_customer_number", true},
		{"auth_username", false},
		{"domain", false},
		{"dns_ttl", false},
		{"log_level", false},
	}
	for _, test := range tests {
		got := Redact(test.name, "value")
		if (got == Hidden) != test.hidden {
			t.Errorf("Redact(%q) = %q, want hidden=%v", test.name, got, test.hidden)
		}
	}
}

func TestFormats(t *testing.T) {
	var buffer bytes.Buffer
	Init(&buffer)
	t.Cleanup(func() { Init(os.Stderr); SetLevel("info") })
	SetLevel("debug")
	for _, format := range []string{"auto", "text", "pretty", "json"} {
		t.Run(format, func(t *testing.T) {
			buffer.Reset()
			if err := SetFormat(format); err != nil {
				t.Fatal(err)
			}
			slog.Info("record updated", "hostname", "home.example.com", "ttl", 60)
			out := buffer.String()
			switch format {
			case "json":
				var entry map[string]any
				if err := json.Unmarshal(buffer.Bytes(), &entry); err != nil {
					t.Fatal(err)
				}
				if entry["level"] != "INFO" || entry["msg"] != "record updated" || entry["hostname"] != "home.example.com" || entry["ttl"] != float64(60) || entry["time"] == nil {
					t.Fatalf("unexpected JSON: %v", entry)
				}
			case "pretty":
				if !strings.Contains(out, "INFO   record updated  hostname=home.example.com ttl=60") || strings.Contains(out, "\x1b[") {
					t.Fatalf("unexpected pretty output: %q", out)
				}
			default:
				if !strings.Contains(out, "level=INFO msg=\"record updated\" hostname=home.example.com ttl=60") {
					t.Fatalf("unexpected text output: %q", out)
				}
			}
		})
	}
	if err := SetFormat("invalid"); err == nil {
		t.Fatal("accepted invalid format")
	}
}

func TestPrettyEscapesMessageAndFields(t *testing.T) {
	var buffer bytes.Buffer
	Init(&buffer)
	t.Cleanup(func() { Init(os.Stderr); SetLevel("info") })
	if err := SetFormat("pretty"); err != nil {
		t.Fatal(err)
	}
	slog.Warn("quoted \"message\"\nnext", "detail", "untrusted\nvalue")
	out := buffer.String()
	if strings.Count(out, "\n") != 1 || !strings.Contains(out, `quoted \"message\"\nnext`) || !strings.Contains(out, `detail="untrusted\nvalue"`) {
		t.Fatalf("unexpected pretty output: %q", out)
	}
}
