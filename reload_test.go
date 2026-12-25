package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/server"
	"github.com/treestack/homeddns/internal/status"
	"github.com/treestack/homeddns/internal/update"
)

// tokenProvider writes records whose value shows which token it was built with.
type tokenProvider struct {
	token  string
	closed atomic.Int32
	writes *[]string
}

func (p *tokenProvider) Name() string { return "fake" }
func (p *tokenProvider) Get(context.Context, string, string, string) (provider.Record, error) {
	return provider.Record{}, provider.ErrNotFound
}
func (p *tokenProvider) Upsert(_ context.Context, _ string, r provider.Record) (bool, error) {
	*p.writes = append(*p.writes, p.token+":"+r.Value)
	return true, nil
}
func (p *tokenProvider) Delete(context.Context, string, provider.Record) error { return nil }
func (p *tokenProvider) Close(context.Context) error                           { p.closed.Add(1); return nil }

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

func TestServerFollowsRotatedSecretFiles(t *testing.T) {
	dir := t.TempDir()
	password, token := filepath.Join(dir, "password"), filepath.Join(dir, "token")
	writeFile(t, password, "old-password")
	writeFile(t, token, "old-token")

	var writes []string
	var (
		mu      sync.Mutex
		created []*tokenProvider
	)
	createdCopy := func() []*tokenProvider {
		mu.Lock()
		defer mu.Unlock()
		return append([]*tokenProvider(nil), created...)
	}
	registry := provider.NewRegistry()
	registry.Register("fake", func(_ context.Context, settings provider.Settings) (provider.Provider, error) {
		p := &tokenProvider{token: settings("CLOUDFLARE_API_TOKEN"), writes: &writes}
		mu.Lock()
		created = append(created, p)
		mu.Unlock()
		return p, nil
	})
	vars := map[string]string{
		"AUTH_USERNAME":             "dyndns",
		"AUTH_PASSWORD_FILE":        password,
		"CLOUDFLARE_API_TOKEN_FILE": token,
		"DNS_PROVIDER":              "fake",
		"SECRET_RELOAD_INTERVAL":    "1",
		"ALLOWED_HOSTNAMES":         "home.example.com",
		"DOMAIN":                    "example.com",
	}
	cfg, err := config.Load(registry, func(name string) string { return vars[name] })
	if err != nil {
		t.Fatal(err)
	}
	cfg.SecretReloadInterval = 10 * time.Millisecond // do not wait seconds in a test

	first, err := registry.New(context.Background(), cfg.Provider, cfg.Settings)
	if err != nil {
		t.Fatal(err)
	}
	p, credentials, err := withSecretReload(context.Background(), registry, cfg, first)
	if err != nil {
		t.Fatal(err)
	}
	handler := server.Handler(server.Config{
		Credentials: credentials,
		Service: &update.Service{
			Provider: p, Domain: cfg.Domain, TTL: cfg.TTL, Allowlist: cfg.AllowedHostnames,
			Status: status.New(nil),
		},
	})
	request := func(user, pass string) int {
		req := httptest.NewRequest("GET", "/nic/update?hostname=home.example.com&myip=93.184.216.34", nil)
		req.SetBasicAuth(user, pass)
		req.RemoteAddr = "203.0.113.9:1234"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := request("dyndns", "old-password"); code != http.StatusOK {
		t.Fatalf("login with the first password: %d", code)
	}
	if len(writes) != 1 || !strings.HasPrefix(writes[0], "old-token:") {
		t.Fatalf("first update wrote %v", writes)
	}

	// Rotate both secrets.
	writeFile(t, token, "new-token")
	writeFile(t, password, "new-password")
	deadline := time.Now().Add(5 * time.Second)
	for request("dyndns", "new-password") != http.StatusOK {
		if time.Now().After(deadline) {
			t.Fatal("rotated password was not accepted")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if code := request("dyndns", "old-password"); code != http.StatusUnauthorized {
		t.Errorf("old password after rotation: %d, want 401", code)
	}
	if last := writes[len(writes)-1]; !strings.HasPrefix(last, "new-token:") {
		t.Errorf("update after rotation used %q, want the new token", last)
	}
	if createdCopy()[0].closed.Load() != 1 {
		t.Errorf("first provider closed %d times, want 1", createdCopy()[0].closed.Load())
	}

	// Closing stops the watching before it releases the provider; later
	// changes are not applied and the current provider is closed once.
	if err := p.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	count := len(createdCopy())
	writeFile(t, token, "even-newer-token")
	time.Sleep(100 * time.Millisecond)
	if len(createdCopy()) != count {
		t.Error("a provider was created after Close")
	}
	if current := createdCopy()[count-1]; current.closed.Load() != 1 {
		t.Errorf("current provider closed %d times, want 1", current.closed.Load())
	}
}

func TestNoWatchingWithoutFilesOrWhenOff(t *testing.T) {
	registry := provider.NewRegistry()
	fake := &tokenProvider{writes: new([]string)}
	registry.Register("fake", func(context.Context, provider.Settings) (provider.Provider, error) { return fake, nil })

	for name, vars := range map[string]map[string]string{
		"direct values": {"AUTH_USERNAME": "u", "AUTH_PASSWORD": "p", "DNS_PROVIDER": "fake"},
		"switched off": {"AUTH_USERNAME": "u", "AUTH_PASSWORD_FILE": writeTemp(t, "p"), "DNS_PROVIDER": "fake",
			"SECRET_RELOAD_INTERVAL": "0"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.Load(registry, func(n string) string { return vars[n] })
			if err != nil {
				t.Fatal(err)
			}
			p, creds, err := withSecretReload(context.Background(), registry, cfg, fake)
			if err != nil || creds == nil {
				t.Fatal(err)
			}
			if p != provider.Provider(fake) {
				t.Error("the provider was wrapped although nothing is watched")
			}
		})
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	writeFile(t, path, content)
	return path
}
