package auth

import (
	"encoding/base64"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/metrics"
)

// Config configures the Basic Auth middleware.
type Config struct {
	Username string
	Password string
	// Credentials, if set, is used instead of Username and Password and can
	// be replaced while the server runs.
	Credentials *Credentials
	// Resolver determines the client address used for the failure limit.
	Resolver clientip.Resolver
	// Limiter counts failed logins; it must not be nil.
	Limiter *Limiter
	// UserHeader, if set, names a header that authenticates the request
	// when a trusted proxy (per Resolver) sends it with a non-empty value.
	UserHeader string
	// UserHeaderPath is the only path, as sent (not percent-decoded), on
	// which UserHeader is honoured. Go's router serves "/%73tatus" as
	// "/status", but a proxy matching the raw path would not apply its
	// login there. Empty means the header is never honoured.
	UserHeaderPath string
	// Metrics, if set, counts failed logins and blocked requests.
	Metrics *metrics.Counters
}

// Middleware requires HTTP Basic credentials matching config, or the
// configured user header from a trusted proxy, before passing a request to
// next. Clients over the failure limit get 429 even with valid credentials.
func Middleware(config Config, next http.Handler) http.Handler {
	credentials := config.Credentials
	if credentials == nil {
		credentials = NewCredentials(config.Username, config.Password)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// An unresolvable client shares the zero-address bucket.
		client, _ := config.Resolver.Resolve(r)

		if config.Limiter.Blocked(client) {
			config.Metrics.Blocked()
			slog.Warn("too many failed logins, request rejected", "client", client.String())
			w.Header().Set("Retry-After", strconv.Itoa(int(Window.Seconds())))
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return
		}

		if config.UserHeader != "" && config.UserHeaderPath != "" &&
			r.URL.EscapedPath() == config.UserHeaderPath && config.Resolver.PeerTrusted(r) {
			if proxyUser := strings.TrimSpace(r.Header.Get(config.UserHeader)); proxyUser != "" {
				// Deliberately no Limiter.Reset: only a correct password
				// proves the client stopped guessing.
				slog.Debug("authenticated by proxy header", "user", proxyUser, "client", client.String())
				next.ServeHTTP(w, r)
				return
			}
		}

		user, password, ok := parseBasic(r.Header.Get("Authorization"))
		// Matches is constant-time and always evaluates both values.
		match := credentials.Matches(user, password)
		if !ok || !match {
			config.Limiter.Fail(client)
			config.Metrics.FailedLogin()
			slog.Warn("failed login", "client", client.String())
			w.Header().Set("WWW-Authenticate", `Basic realm="DynDNS"`)
			http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
			return
		}

		config.Limiter.Reset(client)
		next.ServeHTTP(w, r)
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
