package config

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
)

func testRegistry() *provider.Registry {
	registry := provider.NewRegistry()
	nop := func(context.Context, provider.Settings) (provider.Provider, error) { return nil, nil }
	registry.Register("netcup_ccp", nop)
	registry.Register("aws_route53", nop)
	return registry
}

// env returns a getenv over the given variables plus valid credentials.
func env(vars map[string]string) func(string) string {
	all := map[string]string{"AUTH_USERNAME": "dyndns", "AUTH_PASSWORD": "s3cret-pass"}
	for k, v := range vars {
		all[k] = v
	}
	return func(name string) string { return all[name] }
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	logging.Init(&buffer)
	t.Cleanup(func() { logging.Init(os.Stderr); logging.SetLevel("info") })
	return &buffer
}

func writeOptions(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "options.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	captureLogs(t)
	config, err := Load(testRegistry(), env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if config.Port != 8053 || config.TTL != 60 || config.TLS || config.Provider != "netcup_ccp" ||
		config.Domain != "" || len(config.AllowedHostnames) != 0 || len(config.TrustedProxies) != 0 ||
		config.AllowPrivateIPs || config.StatusUserHeader != "" ||
		config.CertFile != "/ssl/fullchain.pem" || config.KeyFile != "/ssl/privkey.pem" {
		t.Errorf("unexpected defaults: %+v", config)
	}
}

func TestRequiredCredentials(t *testing.T) {
	captureLogs(t)
	for _, missing := range []string{"AUTH_USERNAME", "AUTH_PASSWORD"} {
		config, err := Load(testRegistry(), env(map[string]string{missing: ""}))
		if err != nil {
			t.Fatalf("Load must not require %s: %v", missing, err)
		}
		err = config.RequireCredentials()
		if err == nil || !strings.Contains(err.Error(), missing) {
			t.Errorf("missing %s: err = %v", missing, err)
		}
	}
}

func TestNumericValidation(t *testing.T) {
	captureLogs(t)
	tests := []struct {
		name, value string
		ok          bool
	}{
		{"PORT", "9000", true},
		{"PORT", "70000", false},
		{"PORT", "0", false},
		{"PORT", "http", false},
		{"DNS_TTL", "300", true},
		{"DNS_TTL", "0", false},
		{"DNS_TTL", "-5", false},
		{"DNS_TTL", "one minute", false},
	}
	for _, test := range tests {
		_, err := Load(testRegistry(), env(map[string]string{test.name: test.value}))
		if test.ok != (err == nil) {
			t.Errorf("%s=%q: err = %v, want ok=%v", test.name, test.value, err, test.ok)
		}
		if err != nil && !strings.Contains(err.Error(), test.name) {
			t.Errorf("%s=%q: error does not name the setting: %v", test.name, test.value, err)
		}
	}
}

func TestBooleansAndNormalisation(t *testing.T) {
	captureLogs(t)
	config, err := Load(testRegistry(), env(map[string]string{
		"ALLOW_PRIVATE_IPS": "TRUE",
		"DOMAIN":            "Example.com.",
		"ALLOWED_HOSTNAMES": "home.example.com, *.dyn.example.com",
		"TRUSTED_PROXIES":   "10.0.0.0/8,fd00::/8",
		"DNS_PROVIDER":      "Route53",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !config.AllowPrivateIPs || config.Domain != "example.com" ||
		len(config.AllowedHostnames) != 2 || len(config.TrustedProxies) != 2 || config.Provider != "aws_route53" {
		t.Errorf("unexpected config: %+v", config)
	}
}

// The removed setting CLEANUP_STALE_RECORD is ignored like any unknown
// variable, even with a value that used to be rejected.
func TestRemovedCleanupSettingIgnored(t *testing.T) {
	captureLogs(t)
	for _, value := range []string{"true", "yes"} {
		if _, err := Load(testRegistry(), env(map[string]string{"CLEANUP_STALE_RECORD": value})); err != nil {
			t.Errorf("CLEANUP_STALE_RECORD=%s: %v", value, err)
		}
	}
}

func TestBooleanValues(t *testing.T) {
	captureLogs(t)
	for _, name := range []string{"ALLOW_PRIVATE_IPS", "SSL"} {
		for _, value := range []string{"", "False", "0"} {
			if _, err := Load(testRegistry(), env(map[string]string{name: value})); err != nil {
				t.Errorf("%s=%q: %v", name, value, err)
			}
		}
		_, err := Load(testRegistry(), env(map[string]string{name: "yes"}))
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s=yes: error does not name the setting: %v", name, err)
		}
	}
}

func TestInvalidValues(t *testing.T) {
	captureLogs(t)
	tests := map[string]string{
		"TRUSTED_PROXIES": "10.0.0.0/8,not-an-ip",
		"DNS_PROVIDER":    "cloudflare",
	}
	for name, value := range tests {
		_, err := Load(testRegistry(), env(map[string]string{name: value}))
		if err == nil {
			t.Errorf("%s=%q accepted", name, value)
		}
	}
	_, err := Load(testRegistry(), env(map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8,not-an-ip"}))
	if err == nil || !strings.Contains(err.Error(), "not-an-ip") {
		t.Errorf("TRUSTED_PROXIES error does not name the entry: %v", err)
	}
}

func TestStatusUserHeader(t *testing.T) {
	captureLogs(t)
	config, err := Load(testRegistry(), env(map[string]string{"STATUS_USER_HEADER": " remote-user "}))
	if err != nil {
		t.Fatal(err)
	}
	if config.StatusUserHeader != "Remote-User" {
		t.Errorf("StatusUserHeader = %q, want Remote-User", config.StatusUserHeader)
	}
	_, err = Load(testRegistry(), env(map[string]string{"STATUS_USER_HEADER": "Remote User"}))
	if err == nil || !strings.Contains(err.Error(), "STATUS_USER_HEADER") {
		t.Errorf("invalid header name: err = %v, want error naming STATUS_USER_HEADER", err)
	}
}

func TestCertificatePaths(t *testing.T) {
	captureLogs(t)
	config, err := Load(testRegistry(), env(map[string]string{"CERTFILE": "my.pem", "KEYFILE": "/etc/key.pem"}))
	if err != nil {
		t.Fatal(err)
	}
	if config.CertFile != "/ssl/my.pem" || config.KeyFile != "/etc/key.pem" {
		t.Errorf("paths = %s, %s", config.CertFile, config.KeyFile)
	}

	dir := t.TempDir()
	cert := filepath.Join(dir, "cert.pem")
	os.WriteFile(cert, []byte("x"), 0o600)
	missingKey := filepath.Join(dir, "missing.pem")
	_, err = Load(testRegistry(), env(map[string]string{"SSL": "true", "CERTFILE": cert, "KEYFILE": missingKey}))
	if err == nil || !strings.Contains(err.Error(), missingKey) {
		t.Errorf("missing key file: err = %v", err)
	}

	os.WriteFile(missingKey, []byte("x"), 0o600)
	config, err = Load(testRegistry(), env(map[string]string{"SSL": "1", "CERTFILE": cert, "KEYFILE": missingKey}))
	if err != nil || !config.TLS {
		t.Errorf("TLS with existing files: %v, tls=%v", err, config != nil && config.TLS)
	}
}

func TestOptionsFile(t *testing.T) {
	captureLogs(t)
	path := writeOptions(t, `{
		"dns_ttl": 120,
		"domain": "",
		"auth password": "from-options",
		"allow_private_ips": true,
		"log_level": "warn"
	}`)
	config, err := Load(testRegistry(), env(map[string]string{
		"ADDON_OPTIONS_PATH": path,
		"DNS_TTL":            "60",
		"DOMAIN":             "example.com",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if config.TTL != 120 {
		t.Errorf("option did not override environment: ttl=%d", config.TTL)
	}
	if config.Domain != "example.com" {
		t.Errorf("empty option did not fall through: domain=%q", config.Domain)
	}
	if config.Password != "from-options" || !config.AllowPrivateIPs {
		t.Errorf("key mapping/text conversion failed: %+v", config)
	}
	if config.Settings("LOG_LEVEL") != "warn" {
		t.Errorf("providers do not see options: %q", config.Settings("LOG_LEVEL"))
	}
}

func TestOptionsFileProblemsAreWarnings(t *testing.T) {
	for name, path := range map[string]string{
		"invalid JSON":  writeOptions(t, `{not json`),
		"trailing text": writeOptions(t, `{"domain": "file.example.org"} trailing`),
		"two objects":   writeOptions(t, `{"domain": "file.example.org"}{"dns_ttl": 5}`),
		"missing file":  filepath.Join(t.TempDir(), "absent.json"),
	} {
		t.Run(name, func(t *testing.T) {
			logs := captureLogs(t)
			config, err := Load(testRegistry(), env(map[string]string{"ADDON_OPTIONS_PATH": path, "DOMAIN": "example.com"}))
			if err != nil || config.Domain != "example.com" {
				t.Fatalf("environment not used alone: %v", err)
			}
			if !strings.Contains(logs.String(), "level=WARN") {
				t.Errorf("no warning logged:\n%s", logs)
			}
		})
	}
}

func TestOptionsFileTrailingWhitespace(t *testing.T) {
	path := writeOptions(t, "{\"domain\": \"file.example.org\"}\n\n  ")
	config, err := Load(testRegistry(), env(map[string]string{"ADDON_OPTIONS_PATH": path, "DOMAIN": "example.com"}))
	if err != nil || config.Domain != "file.example.org" {
		t.Fatalf("domain = %q, %v; want the option from the file", config.Domain, err)
	}
}

func TestSecretsNotLogged(t *testing.T) {
	logs := captureLogs(t)
	path := writeOptions(t, `{"netcup_api_password": "opt-api-pass", "netcup_api_key": "opt-api-key", "netcup_customer_number": "424242"}`)
	_, err := Load(testRegistry(), env(map[string]string{
		"ADDON_OPTIONS_PATH": path,
		"LOG_LEVEL":          "debug",
		"AUTH_PASSWORD":      "env-auth-pass",
	}))
	if err != nil {
		t.Fatal(err)
	}
	out := logs.String()
	for _, secret := range []string{"opt-api-pass", "opt-api-key", "424242", "env-auth-pass"} {
		if strings.Contains(out, secret) {
			t.Errorf("secret %q in logs:\n%s", secret, out)
		}
	}
	if !strings.Contains(out, "NETCUP_API_PASSWORD") || !strings.Contains(out, logging.Hidden) {
		t.Errorf("option not logged with hidden value:\n%s", out)
	}
	if !strings.Contains(out, "configuration loaded") || !strings.Contains(out, "provider=netcup_ccp") {
		t.Errorf("summary missing:\n%s", out)
	}
}

func TestLogLevelFromOptions(t *testing.T) {
	logs := captureLogs(t)
	path := writeOptions(t, `{"log_level": "debug"}`)
	if _, err := Load(testRegistry(), env(map[string]string{"ADDON_OPTIONS_PATH": path})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "configuration details") {
		t.Errorf("debug level from options not applied:\n%s", logs)
	}
}

func TestLogFormatFromOptions(t *testing.T) {
	logs := captureLogs(t)
	path := writeOptions(t, `{"log_format":"json","log_level":"debug","auth_password":"secret-test"}`)
	_, err := Load(testRegistry(), env(map[string]string{"ADDON_OPTIONS_PATH": path, "LOG_FORMAT": "text"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("non-JSON log: %q", line)
		}
	}
	if strings.Contains(logs.String(), "secret-test") || !strings.Contains(logs.String(), logging.Hidden) {
		t.Fatalf("redaction failed: %s", logs)
	}
}
