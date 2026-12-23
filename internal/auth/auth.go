package auth

import (
	"encoding/base64"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/hostname"
)

// Config configures the Basic Auth middleware.
type Config struct {
	// Username and Password form the AUTH_USERNAME client with the
	// plain-text password and Allowlist, if Username is set.
	Username  string
	Password  string
	Allowlist hostname.Allowlist
	// Clients are further clients, e.g. from CLIENTS_FILE.
	Clients []Client
	// Resolver determines the client address used for the failure limit.
	Resolver clientip.Resolver
	// Limiter counts failed logins; it must not be nil.
	Limiter *Limiter
}

// Middleware requires HTTP Basic credentials of a configured client before
// passing a request to next, with the client in the request context (see
// ClientFrom). Addresses over the failure limit get 429 even with valid
// credentials.
func Middleware(config Config, next http.Handler) http.Handler {
	list := config.Clients
	if config.Username != "" {
		list = append([]Client{PlainClient(config.Username, config.Password, config.Allowlist)}, list...)
	}
	known := newClients(list)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// An unresolvable client shares the zero-address bucket.
		address, _ := config.Resolver.Resolve(r)

		if config.Limiter.Blocked(address) {
			slog.Warn("too many failed logins, request rejected", "client", address.String())
			w.Header().Set("Retry-After", strconv.Itoa(int(Window.Seconds())))
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return
		}

		user, password, ok := parseBasic(r.Header.Get("Authorization"))
		// The password is checked even for a malformed header, so timing
		// reveals nothing.
		client, match, err := known.check(r.Context(), user, password)
		if err != nil {
			slog.Warn("login not checked", "client", address.String(), "reason", err.Error())
			w.Header().Set("WWW-Authenticate", `Basic realm="DynDNS"`)
			http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
			return
		}
		if !ok || !match {
			config.Limiter.Fail(address)
			slog.Warn("failed login", "client", address.String())
			w.Header().Set("WWW-Authenticate", `Basic realm="DynDNS"`)
			http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
			return
		}

		config.Limiter.Reset(address)
		next.ServeHTTP(w, r.WithContext(withClient(r.Context(), client)))
	})
}

// parseBasic extracts the credentials of a "Basic <base64>" header.
func parseBasic(header string) (user, password string, ok bool) {
	encoded, found := strings.CutPrefix(header, "Basic ")
	if !found {
		return "", "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return "", "", false
	}
	return strings.Cut(string(decoded), ":")
}
