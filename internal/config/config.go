package config

import (
	"fmt"
	"log/slog"
	"net/netip"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
)

// Defaults for optional settings.
const (
	DefaultPort     = 8053
	DefaultTTL      = 60
	DefaultCertFile = "/ssl/fullchain.pem"
	DefaultKeyFile  = "/ssl/privkey.pem"
	// DefaultSecretReloadInterval is the default of SECRET_RELOAD_INTERVAL, in seconds.
	DefaultSecretReloadInterval = 10
	sslDir                      = "/ssl/"
)

// Config is the validated configuration.
type Config struct {
	Port               int
	Username           string
	Password           string
	Provider           string // registered provider name
	Domain             string // optional zone, lower case without trailing dot
	TTL                int
	AllowedHostnames   hostname.Allowlist
	TrustedProxies     []netip.Prefix
	StatusUserHeader   string // canonical header name, empty when unset
	AllowPrivateIPs    bool
	CleanupStaleRecord bool
	TLS                bool
	CertFile           string
	KeyFile            string

	// SecretFiles are the secret settings read from <NAME>_FILE files, with
	// their paths. SecretReloadInterval is how often they are checked for
	// changes; 0 turns reloading off.
	SecretFiles          map[string]string
	SecretReloadInterval time.Duration

	// Settings is the lookup providers read their own settings from.
	Settings provider.Settings
}

// Load reads the settings (Home Assistant options file named by
// ADDON_OPTIONS_PATH, then the environment), applies LOG_LEVEL and
// validates everything. getenv is the process environment lookup.
func Load(registry *provider.Registry, getenv func(string) string) (*Config, error) {
	// The environment controls diagnostics while reading the options file.
	logging.SetLevel(getenv("LOG_LEVEL"))
	if err := logging.SetFormat(getenv("LOG_FORMAT")); err != nil {
		_ = logging.SetFormat("auto")
	}
	var options map[string]string
	path := getenv("ADDON_OPTIONS_PATH")
	if path != "" {
		options = LoadOptions(path)
	}
	if err := checkSecretFiles(directLookup(options, getenv)); err != nil {
		return nil, err
	}
	settings := NewSettings(options, getenv)
	logging.SetLevel(settings("LOG_LEVEL"))
	if err := logging.SetFormat(settings("LOG_FORMAT")); err != nil {
		return nil, err
	}
	if options != nil {
		logOptions(path, options)
	}

	config := &Config{Settings: settings}
	var err error

	config.Username = settings("AUTH_USERNAME")
	config.Password = settings("AUTH_PASSWORD")
	if config.Port, err = intSetting(settings, "PORT", DefaultPort, 1, 65535); err != nil {
		return nil, err
	}
	if config.TTL, err = intSetting(settings, "DNS_TTL", DefaultTTL, 1, 0); err != nil {
		return nil, err
	}
	if config.Provider, err = registry.Resolve(settings("DNS_PROVIDER")); err != nil {
		return nil, err
	}

	config.Domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(settings("DOMAIN"))), ".")
	config.AllowedHostnames = hostname.ParseAllowlist(settings("ALLOWED_HOSTNAMES"))
	if config.TrustedProxies, err = clientip.ParsePrefixes(settings("TRUSTED_PROXIES")); err != nil {
		return nil, fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}
	if config.StatusUserHeader, err = headerName(settings, "STATUS_USER_HEADER"); err != nil {
		return nil, err
	}
	if config.AllowPrivateIPs, err = boolSetting(settings, "ALLOW_PRIVATE_IPS"); err != nil {
		return nil, err
	}
	if config.CleanupStaleRecord, err = boolSetting(settings, "CLEANUP_STALE_RECORD"); err != nil {
		return nil, err
	}

	config.SecretFiles = SecretFiles(directLookup(options, getenv))
	interval, err := intSetting(settings, "SECRET_RELOAD_INTERVAL", DefaultSecretReloadInterval, 0, 0)
	if err != nil {
		return nil, err
	}
	config.SecretReloadInterval = time.Duration(interval) * time.Second

	if config.TLS, err = boolSetting(settings, "SSL"); err != nil {
		return nil, err
	}
	config.CertFile = certPath(settings("CERTFILE"), DefaultCertFile)
	config.KeyFile = certPath(settings("KEYFILE"), DefaultKeyFile)
	if config.TLS {
		for _, file := range []string{config.CertFile, config.KeyFile} {
			if _, err := os.Stat(file); err != nil {
				return nil, fmt.Errorf("TLS file %s not found: %w", file, err)
			}
		}
	}

	config.logSummary()
	return config, nil
}

// RequireCredentials reports a missing AUTH_USERNAME or AUTH_PASSWORD.
// Only the server needs them.
func (c *Config) RequireCredentials() error {
	if c.Username == "" {
		return fmt.Errorf("AUTH_USERNAME is required")
	}
	if c.Password == "" {
		return fmt.Errorf("AUTH_PASSWORD is required")
	}
	return nil
}

// intSetting parses an integer setting. max 0 means no upper bound.
func intSetting(settings provider.Settings, name string, fallback, min, max int) (int, error) {
	text := strings.TrimSpace(settings(name))
	if text == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < min || (max > 0 && value > max) {
		if max > 0 {
			return 0, fmt.Errorf("invalid %s %q: must be a number from %d to %d", name, text, min, max)
		}
		return 0, fmt.Errorf("invalid %s %q: must be a number of at least %d", name, text, min)
	}
	return value, nil
}

// boolSetting parses a boolean setting, case-insensitively; empty is false.
func boolSetting(settings provider.Settings, name string) (bool, error) {
	text := strings.TrimSpace(settings(name))
	switch strings.ToLower(text) {
	case "true", "1":
		return true, nil
	case "", "false", "0":
		return false, nil
	}
	return false, fmt.Errorf("invalid %s %q: must be true, false, 1 or 0", name, text)
}

// headerName parses an optional HTTP header name setting: letters, digits
// and '-', returned in canonical form.
func headerName(settings provider.Settings, name string) (string, error) {
	value := strings.TrimSpace(settings(name))
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return "", fmt.Errorf("invalid %s %q: must be a header name of letters, digits and '-'", name, value)
		}
	}
	return textproto.CanonicalMIMEHeaderKey(value), nil
}

// certPath resolves a certificate setting; relative paths are below /ssl/.
func certPath(value, fallback string) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return fallback
	case strings.HasPrefix(value, "/"):
		return value
	default:
		return sslDir + value
	}
}

func (c *Config) logSummary() {
	slog.Info("configuration loaded",
		"provider", c.Provider, "domain", c.Domain, "port", c.Port, "ttl", c.TTL, "tls", c.TLS)
	slog.Debug("configuration details",
		"allowed_hostnames", strings.Join(c.AllowedHostnames, ","),
		"trusted_proxies", fmt.Sprint(c.TrustedProxies),
		"status_user_header", c.StatusUserHeader,
		"allow_private_ips", c.AllowPrivateIPs,
		"cleanup_stale_record", c.CleanupStaleRecord,
		"certfile", c.CertFile, "keyfile", c.KeyFile)
}
