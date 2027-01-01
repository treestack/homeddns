// Package server exposes the update use case over HTTP: the dyndns2 update
// endpoint, the status page, the health endpoint, and the server lifecycle.
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/metrics"
	"github.com/treestack/homeddns/internal/update"
)

// Server timeouts.
const (
	ReadTimeout = 15 * time.Second
	// WriteTimeout covers handling the request too, so it must exceed
	// update.DefaultTimeout for a slow provider to still produce a 911.
	WriteTimeout    = update.DefaultTimeout + 5*time.Second
	IdleTimeout     = 60 * time.Second
	ShutdownTimeout = 30 * time.Second
)

// Config configures the HTTP server.
type Config struct {
	Port     int
	TLS      bool
	CertFile string
	KeyFile  string

	Username       string
	Password       string
	TrustedProxies []netip.Prefix
	// StatusUserHeader authenticates /status requests from trusted proxies.
	StatusUserHeader string
	// Version is shown on the status page and in the metrics.
	Version string

	// Service applies updates; its Provider is closed when Run returns.
	Service *update.Service
}

// Handler returns the HTTP handler with all endpoints.
func Handler(config Config) http.Handler {
	resolver := clientip.Resolver{Trusted: config.TrustedProxies}
	// One limiter for both update endpoints, so guesses count together.
	limiter := auth.NewLimiter(time.Now)
	// Counted by the auth middleware and the update handlers, served by /metrics.
	counters := metrics.New()
	authConfig := auth.Config{
		Username: config.Username,
		Password: config.Password,
		Resolver: resolver,
		Limiter:  limiter,
		Metrics:  counters,
	}
	protect := func(h http.Handler) http.Handler { return auth.Middleware(authConfig, h) }
	// Only the status page honours the proxy user header.
	statusAuth := authConfig
	statusAuth.UserHeader = config.StatusUserHeader
	statusAuth.UserHeaderPath = "/status"

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintln(w, "OK")
	})
	mux.Handle("/status", auth.Middleware(statusAuth, statusHandler(config.Service.Status, config.Version, time.Now)))
	mux.Handle("/metrics", protect(metricsHandler(counters, config.Service.Status, config.Version, time.Now())))
	updateEndpoint := protect(updateHandler(config.Service, counters, resolver))
	mux.Handle("/nic/update", updateEndpoint)
	mux.Handle("/nic/update/", updateEndpoint) // trailing slash, as some routers send it
	// The bare address leads browsers to the status page. The relative
	// target keeps a path prefix a reverse proxy may add.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "status")
		w.WriteHeader(http.StatusFound)
	})
	return mux
}

// updateHandler serves the dyndns2 endpoint: hostname in the query,
// addresses in the response.
func updateHandler(service *update.Service, counters *metrics.Counters, resolver clientip.Resolver) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		query, err := updateParameters(r.URL.RawQuery)
		if err != nil {
			// Neither the query nor its values are logged: they may hold secrets.
			slog.Warn("malformed update request", "reason", err.Error())
			counters.Update(string(update.Failure))
			writeResult(w, update.Result{Status: update.Failure})
			return
		}
		in := update.Input{Hostname: query.Get("hostname"), MyIP: query.Get("myip"), MyIPv6: query.Get("myipv6")}
		in.Client, in.ClientErr = resolver.Resolve(r)

		result := service.Apply(r.Context(), in)
		counters.Update(string(result.Status))
		writeResult(w, result)
	})
}

// updateParameters decodes the query of an update request. Unlike
// URL.Query it fails on undecodable pairs instead of dropping them, and on
// a repeated hostname, myip or myipv6, so a broken request never updates.
func updateParameters(rawQuery string) (url.Values, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nil, errors.New("query cannot be decoded")
	}
	for _, key := range []string{"hostname", "myip", "myipv6"} {
		if len(query[key]) > 1 {
			return nil, fmt.Errorf("parameter %s is repeated", key)
		}
	}
	return query, nil
}

func writeResult(w http.ResponseWriter, result update.Result) {
	code := http.StatusOK
	if result.Status == update.NoHost {
		code = http.StatusForbidden
	}
	body := string(result.Status)
	if len(result.Addresses) > 0 {
		body += " " + result.AddressList()
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(code)
	fmt.Fprintln(w, body)
}

// Run serves until ctx is cancelled, then shuts down gracefully. The
// provider is closed in every case, including when listening fails.
func Run(ctx context.Context, config Config) error {
	provider := config.Service.Provider
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
		defer cancel()
		if err := provider.Close(closeCtx); err != nil {
			slog.Warn("closing provider failed", "provider", provider.Name(), "error", err.Error())
		}
	}()

	if len(config.Service.Allowlist) == 0 {
		slog.Warn("ALLOWED_HOSTNAMES is not set: authenticated clients can update any hostname the provider manages")
	}

	// Loaded before the port is taken, so unreadable files stop the
	// server here instead of failing the first handshake.
	var tlsConfig *tls.Config
	if config.TLS {
		certs, err := newCertSource(config.CertFile, config.KeyFile)
		if err != nil {
			return err
		}
		tlsConfig = &tls.Config{GetCertificate: certs.GetCertificate}
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Port))
	if err != nil {
		return fmt.Errorf("listen on port %d: %w", config.Port, err)
	}
	server := &http.Server{
		Handler:      Handler(config),
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
		IdleTimeout:  IdleTimeout,
		TLSConfig:    tlsConfig,
	}

	served := make(chan error, 1)
	go func() {
		if config.TLS {
			slog.Info("listening with TLS", "port", config.Port, "provider", provider.Name())
			// The certificate comes from TLSConfig, which reloads it
			// when the files are replaced.
			served <- server.ServeTLS(listener, "", "")
		} else {
			slog.Info("listening without TLS", "port", config.Port, "provider", provider.Name())
			served <- server.Serve(listener)
		}
	}()

	select {
	case err := <-served:
		return fmt.Errorf("server failed: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server failed: %w", err)
	}
	slog.Info("stopped")
	return nil
}
