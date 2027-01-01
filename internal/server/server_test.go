package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/metrics"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
	"github.com/treestack/homeddns/internal/status"
	"github.com/treestack/homeddns/internal/update"
)

func quietLogs(t *testing.T) {
	t.Helper()
	logging.Init(io.Discard)
	t.Cleanup(func() { logging.Init(os.Stderr) })
}

func testConfig(fake *providertest.Fake, allow string) Config {
	proxies, _ := clientip.ParsePrefixes("10.0.0.0/8")
	return Config{
		Username:       "dyndns",
		Password:       "pw",
		TrustedProxies: proxies,
		Service: &update.Service{
			Provider:  fake,
			TTL:       60,
			Allowlist: hostname.ParseAllowlist(allow),
		},
	}
}

type response struct {
	code   int
	body   string
	header http.Header
}

func call(handler http.Handler, method, target, remote string, authenticated bool) response {
	req := httptest.NewRequest(method, target, nil)
	req.RemoteAddr = remote
	if authenticated {
		req.SetBasicAuth("dyndns", "pw")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return response{rec.Code, rec.Body.String(), rec.Header()}
}

func TestEndpoints(t *testing.T) {
	quietLogs(t)
	const client = "198.51.0.99:4711"
	tests := []struct {
		name       string
		method     string
		target     string
		remote     string
		auth       bool
		existing   []provider.Record
		allow      string
		wantCode   int
		wantBody   string
		wantRecord string // "type value" of home.example.com or *.example.com after the call
	}{
		{"standard update", "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, true, nil, "", 200, "good 198.51.0.10\n", "A 198.51.0.10"},
		{"standard with trailing slash", "GET", "/nic/update/?hostname=home.example.com&myip=198.51.0.10", client, true, nil, "", 200, "good 198.51.0.10\n", "A 198.51.0.10"},
		{"standard dual stack", "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10", client, true, nil, "", 200, "good 198.51.0.10,2a01:4f8::10\n", "AAAA 2a01:4f8::10"},
		{"standard nochg", "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, true,
			[]provider.Record{{Name: "home.example.com", Type: "A", Value: "198.51.0.10"}}, "", 200, "nochg 198.51.0.10\n", "A 198.51.0.10"},
		{"automatic address", "GET", "/nic/update?hostname=home.example.com", "[2a01:4f8::10]:4711", true, nil, "", 200, "good 2a01:4f8::10\n", "AAAA 2a01:4f8::10"},
		{"missing hostname", "GET", "/nic/update", client, true, nil, "", 200, "notfqdn\n", ""},
		{"hostname as path", "GET", "/home.example.com", client, true, nil, "", 404, "", ""},
		{"root redirects", "GET", "/", client, false, nil, "", 302, "", ""},
		{"root post", "POST", "/", client, true, nil, "", 405, "", ""},
		{"below root", "GET", "/index.html", client, true, nil, "", 404, "", ""},
		{"not allowed", "GET", "/nic/update?hostname=nas.example.com&myip=198.51.0.10", client, true, nil, "home.example.com", 403, "nohost\n", ""},
		{"rejected address", "GET", "/nic/update?hostname=home.example.com&myip=10.0.0.1", client, true, nil, "", 200, "911\n", ""},
		{"post", "POST", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, true, nil, "", 405, "", ""},
		{"no credentials", "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, false, nil, "", 401, "", ""},
		{"health without credentials", "GET", "/health", client, false, nil, "", 200, "OK\n", ""},
		{"health any method", "POST", "/health", client, false, nil, "", 200, "OK\n", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := providertest.NewFake(test.existing...)
			got := call(Handler(testConfig(fake, test.allow)), test.method, test.target, test.remote, test.auth)
			if got.code != test.wantCode {
				t.Fatalf("status = %d, want %d (body %q)", got.code, test.wantCode, got.body)
			}
			if test.wantBody != "" {
				if got.body != test.wantBody {
					t.Fatalf("body = %q, want %q", got.body, test.wantBody)
				}
				if ct := got.header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
					t.Errorf("Content-Type = %q", ct)
				}
			}
			if test.wantRecord != "" {
				name, spec := "home.example.com", test.wantRecord
				if rest, ok := strings.CutPrefix(spec, "wildcard "); ok {
					name, spec = "*.example.com", rest
				}
				recordType, value, _ := strings.Cut(spec, " ")
				if r, ok := fake.Record(name, recordType); !ok || r.Value != value {
					t.Fatalf("record %s %s = %+v, %v; want %s", name, recordType, r, ok, value)
				}
			}
			if test.wantCode >= 400 && len(fake.Calls()) > 0 {
				t.Fatalf("provider called on a rejected request: %v", fake.Calls())
			}
		})
	}
}

func TestMalformedUpdateParameters(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{"undecodable address", "hostname=home.example.com&myip=%zz"},
		{"undecodable second address", "hostname=home.example.com&myip=198.51.0.10&myipv6=%zz"},
		{"undecodable other parameter", "hostname=home.example.com&myip=198.51.0.10&system=%zz"},
		{"semicolon separator", "hostname=home.example.com;myip=198.51.0.10"},
		{"repeated address", "hostname=home.example.com&myip=198.51.0.10&myip=198.51.0.20"},
		{"repeated identical address", "hostname=home.example.com&myip=198.51.0.10&myip=198.51.0.10"},
		{"repeated ipv6 address", "hostname=home.example.com&myipv6=2a01:4f8::10&myipv6=2a01:4f8::20"},
		{"repeated hostname", "hostname=home.example.com&hostname=home.example.com&myip=198.51.0.10"},
		{"malformed query with invalid hostname", "hostname=invalid&myip=%zz"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config, fake := metricsConfig(t)
			handler := Handler(config)
			got := call(handler, "GET", "/nic/update?"+test.query, "198.51.0.99:4711", true)
			if got.code != 200 || got.body != "911\n" {
				t.Fatalf("response = %d %q, want 200 \"911\\n\"", got.code, got.body)
			}
			if calls := fake.Calls(); len(calls) > 0 {
				t.Fatalf("provider called: %v", calls)
			}
			if entries := config.Service.Status.Entries(); len(entries) > 0 {
				t.Fatalf("status history = %+v, want empty", entries)
			}
			metrics := call(handler, "GET", "/metrics", "198.51.0.99:4711", true).body
			if !strings.Contains(metrics, `homeddns_updates_total{result="911"} 1`) {
				t.Errorf("911 not counted:\n%s", metrics)
			}
		})
	}
}

func TestEmptyAddressCountsAsAbsent(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	got := call(Handler(testConfig(fake, "")), "GET", "/nic/update?hostname=home.example.com&myip=", "198.51.0.99:4711", true)
	if got.body != "good 198.51.0.99\n" {
		t.Fatalf("body = %q", got.body)
	}
}

func TestProviderFailureResponse(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	fake.Hook = func(context.Context, string, provider.Record) error { return errors.New("down") }
	handler := Handler(testConfig(fake, ""))
	if got := call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", "198.51.0.99:1", true); got.body != "911 198.51.0.10\n" {
		t.Fatalf("body = %q", got.body)
	}
}

func TestForwardedClientAddress(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	handler := Handler(testConfig(fake, ""))
	req := httptest.NewRequest("GET", "/nic/update?hostname=home.example.com", nil)
	req.RemoteAddr = "10.0.0.2:4711"
	req.Header.Set("X-Forwarded-For", "203.0.0.5, 198.51.0.10")
	req.SetBasicAuth("dyndns", "pw")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Body.String() != "good 198.51.0.10\n" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	return port
}

func TestRunBusyPort(t *testing.T) {
	quietLogs(t)
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Port = listener.Addr().(*net.TCPAddr).Port

	err = Run(context.Background(), config)
	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("err = %v, want listen error", err)
	}
	if !fake.Closed() {
		t.Fatal("provider not closed after listen failure")
	}
}

func TestRunServesAndShutsDown(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Port = freePort(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, config) }()

	url := fmt.Sprintf("http://127.0.0.1:%d/health", config.Port)
	waitFor(t, func() bool {
		resp, err := http.Get(url)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})

	// A request over IPv6 works too (dual-stack listener), if the host has IPv6.
	if ln, err := net.Listen("tcp6", "[::1]:0"); err == nil {
		ln.Close()
		resp, err := http.Get(fmt.Sprintf("http://[::1]:%d/health", config.Port))
		if err != nil {
			t.Fatalf("IPv6 request failed: %v", err)
		}
		resp.Body.Close()
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v after shutdown", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	if !fake.Closed() {
		t.Fatal("provider not closed after shutdown")
	}
}

func TestRunWithTLS(t *testing.T) {
	quietLogs(t)
	certFile, keyFile := writeSelfSigned(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Port = freePort(t)
	config.TLS, config.CertFile, config.KeyFile = true, certFile, keyFile

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Run(ctx, config)

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	waitFor(t, func() bool {
		resp, err := client.Get(fmt.Sprintf("https://127.0.0.1:%d/health", config.Port))
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
	if resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/health", config.Port)); err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			t.Fatal("plain HTTP served while TLS is enabled")
		}
	}
}

func waitFor(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("server did not become ready")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func writeSelfSigned(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600)
	return certFile, keyFile
}

func TestWriteTimeoutExceedsProviderTimeout(t *testing.T) {
	if WriteTimeout <= update.DefaultTimeout {
		t.Fatalf("WriteTimeout %v must exceed the provider timeout %v", WriteTimeout, update.DefaultTimeout)
	}
}

func TestStatusPage(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Service.Status = status.New(nil)
	handler := Handler(config)
	const client = "198.51.0.99:4711"

	empty := call(handler, "GET", "/status", client, true)
	if empty.code != 200 || !strings.Contains(empty.body, "Waiting for the") {
		t.Fatalf("empty page: %d %q", empty.code, empty.body)
	}

	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10", client, true)
	callsBefore := len(fake.Calls())
	got := call(handler, "GET", "/status", client, true)
	if got.code != 200 {
		t.Fatalf("status = %d", got.code)
	}
	for _, want := range []string{"home.example.com", "198.51.0.10", "2a01:4f8::10", "IPv4", "Updated", "just now"} {
		if !strings.Contains(got.body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if len(fake.Calls()) != callsBefore {
		t.Error("status page called the provider")
	}
	if ct := got.header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q", ct)
	}
	if cc := got.header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
	csp := got.header.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	if strings.Contains(got.body, "<script") || strings.Contains(got.body, "http://") || strings.Contains(got.body, "https://") {
		t.Error("page loads scripts or external resources")
	}

	if r := call(handler, "HEAD", "/status", client, true); r.code != 200 {
		t.Errorf("HEAD = %d", r.code)
	}
	if r := call(handler, "POST", "/status", client, true); r.code != 405 {
		t.Errorf("POST = %d, want 405", r.code)
	}
	r := call(handler, "GET", "/status", client, false)
	if r.code != 401 || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("without credentials = %d, WWW-Authenticate %q", r.code, r.header.Get("WWW-Authenticate"))
	}
}

func TestStatusUserHeader(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Service.Status = status.New(nil)
	config.StatusUserHeader = "Remote-User"
	handler := Handler(config)

	get := func(target, remote string) int {
		req := httptest.NewRequest("GET", target, nil)
		req.RemoteAddr = remote
		req.Header.Set("Remote-User", "alice")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := get("/status", "10.0.0.2:4711"); code != 200 {
		t.Errorf("/status from trusted proxy = %d, want 200", code)
	}
	if code := get("/status", "198.51.0.99:4711"); code != 401 {
		t.Errorf("/status from untrusted peer = %d, want 401", code)
	}
	if code := get("/%73tatus", "10.0.0.2:4711"); code != 401 {
		t.Errorf("/%%73tatus with header = %d, want 401", code)
	}
	req := httptest.NewRequest("GET", "/%73tatus", nil)
	req.RemoteAddr = "10.0.0.2:4711"
	req.SetBasicAuth("dyndns", "pw")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<title>HomeDDNS</title>") {
		t.Errorf("/%%73tatus with Basic credentials = %d, want 200 with the status page", rec.Code)
	}
	if code := get("/nic/update?hostname=home.example.com&myip=198.51.0.10", "10.0.0.2:4711"); code != 401 {
		t.Errorf("/nic/update with header = %d, want 401", code)
	}
	if calls := len(fake.Calls()); calls != 0 {
		t.Errorf("provider contacted %d times", calls)
	}
}

func TestStatusPageEscapesHostnames(t *testing.T) {
	store := status.New(nil)
	store.Record("<b>x</b>.example.com", status.Good, nil)
	rec := httptest.NewRecorder()
	statusHandler(store, "", time.Now).ServeHTTP(rec, httptest.NewRequest("GET", "/status", nil))
	if strings.Contains(rec.Body.String(), "<b>x</b>") {
		t.Fatal("hostname not escaped")
	}
}

func TestAgo(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{
		10 * time.Second: "just now", 5 * time.Minute: "5 min ago",
		3 * time.Hour: "3 h ago", 72 * time.Hour: "3 d ago",
	} {
		if got := ago(now, now.Add(-d)); got != want {
			t.Errorf("ago(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestStatusPageShowsVersion(t *testing.T) {
	rec := httptest.NewRecorder()
	statusHandler(status.New(nil), "0.6.1", time.Now).ServeHTTP(rec, httptest.NewRequest("GET", "/status", nil))
	if !strings.Contains(rec.Body.String(), "Version 0.6.1") {
		t.Fatalf("version missing from status page:\n%s", rec.Body.String())
	}
}

func TestHealthShowsNoVersion(t *testing.T) {
	config := testConfig(providertest.NewFake(), "")
	config.Version = "0.6.1"
	rec := httptest.NewRecorder()
	Handler(config).ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if body := rec.Body.String(); body != "OK\n" {
		t.Fatalf("/health body = %q, want %q", body, "OK\n")
	}
}

func metricsConfig(t *testing.T) (Config, *providertest.Fake) {
	t.Helper()
	quietLogs(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "home.example.com")
	config.Service.Status = status.New(nil)
	config.Version = "0.6.1"
	config.StatusUserHeader = "Remote-User"
	return config, fake
}

func TestMetricsEndpoint(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)

	resp := call(handler, "GET", "/metrics", "198.51.0.99:4711", true)
	if resp.code != 200 || resp.header.Get("Content-Type") != metrics.ContentType {
		t.Fatalf("status = %d, Content-Type = %q", resp.code, resp.header.Get("Content-Type"))
	}
	if !strings.Contains(resp.body, `homeddns_build_info{version="0.6.1"} 1`) {
		t.Errorf("build info missing:\n%s", resp.body)
	}
	if resp := call(handler, "HEAD", "/metrics", "198.51.0.99:4711", true); resp.code != 200 {
		t.Errorf("HEAD /metrics = %d, want 200", resp.code)
	}
	if resp := call(handler, "POST", "/metrics", "198.51.0.99:4711", true); resp.code != 405 {
		t.Errorf("POST /metrics = %d, want 405", resp.code)
	}
	if resp := call(handler, "GET", "/metrics", "198.51.0.99:4711", false); resp.code != 401 {
		t.Errorf("GET /metrics without credentials = %d, want 401", resp.code)
	}
	req := httptest.NewRequest("GET", "/metrics", nil)
	req.RemoteAddr = "10.0.0.2:4711"
	req.Header.Set("Remote-User", "alice")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("/metrics with proxy user header = %d, want 401", rec.Code)
	}
}

func TestMetricsCountUpdatesAndLogins(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	const client = "198.51.0.99:4711"

	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, true)
	call(handler, "GET", "/nic/update?hostname=other.example.com&myip=198.51.0.10", client, true)
	call(handler, "GET", "/nic/update/?hostname=other.example.com&myip=198.51.0.10", client, true)
	call(handler, "POST", "/nic/update?hostname=home.example.com", client, true) // 405: not counted
	req := httptest.NewRequest("GET", "/nic/update?hostname=home.example.com", nil)
	req.RemoteAddr = client
	req.SetBasicAuth("dyndns", "wrong") // 401: a failed login, not an update
	handler.ServeHTTP(httptest.NewRecorder(), req)

	body := call(handler, "GET", "/metrics", client, true).body
	for _, line := range []string{
		`homeddns_updates_total{result="good"} 1`,
		`homeddns_updates_total{result="nohost"} 2`,
		`homeddns_updates_total{result="911"} 0`,
		"homeddns_failed_logins_total 1",
		"homeddns_blocked_requests_total 0",
		`homeddns_last_update_success{hostname="home.example.com"} 1`,
	} {
		if !strings.Contains(body, line+"\n") {
			t.Errorf("missing %q in:\n%s", line, body)
		}
	}
}

func TestMetricsCountBlockedRequests(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	for i := 0; i < 11; i++ {
		req := httptest.NewRequest("GET", "/nic/update?hostname=home.example.com", nil)
		req.RemoteAddr = "198.51.0.50:1"
		req.SetBasicAuth("dyndns", "wrong")
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	body := call(handler, "GET", "/metrics", "198.51.0.99:4711", true).body
	if !strings.Contains(body, "homeddns_failed_logins_total 10\n") || !strings.Contains(body, "homeddns_blocked_requests_total 1\n") {
		t.Errorf("login counters wrong:\n%s", body)
	}
	if !strings.Contains(body, `homeddns_updates_total{result="nohost"} 0`+"\n") {
		t.Errorf("rejected requests counted as updates:\n%s", body)
	}
}

func statusRequest(t *testing.T, handler http.Handler, accept string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "/status", nil)
	req.RemoteAddr = "198.51.0.99:4711"
	req.SetBasicAuth("dyndns", "pw")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type statusJSONDoc struct {
	Version   string `json:"version"`
	Started   string `json:"started"`
	Hostnames []struct {
		Hostname   string   `json:"hostname"`
		Status     string   `json:"status"`
		Addresses  []string `json:"addresses"`
		LastUpdate string   `json:"last_update"`
		LastChange *string  `json:"last_change"`
	} `json:"hostnames"`
}

func TestStatusJSON(t *testing.T) {
	config, fake := metricsConfig(t)
	config.Service.Allowlist = nil
	handler := Handler(config)
	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", "198.51.0.99:4711", true)
	// A second nochg-only hostname: the record already exists with this address.
	if _, err := fake.Upsert(context.Background(), "example.com", provider.Record{Name: "quiet.example.com", Type: "A", Value: "198.51.0.20", TTL: 60}); err != nil {
		t.Fatal(err)
	}
	call(handler, "GET", "/nic/update?hostname=quiet.example.com&myip=198.51.0.20", "198.51.0.99:4711", true)

	rec := statusRequest(t, handler, "application/json")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("status = %d, Content-Type = %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Vary") != "Accept" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Vary = %q, Cache-Control = %q", rec.Header().Get("Vary"), rec.Header().Get("Cache-Control"))
	}
	var doc statusJSONDoc
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if doc.Version != "0.6.1" || !strings.HasSuffix(doc.Started, "Z") || len(doc.Hostnames) != 2 {
		t.Fatalf("unexpected document: %+v", doc)
	}
	home, quiet := doc.Hostnames[0], doc.Hostnames[1]
	if home.Hostname != "home.example.com" || home.Status != "good" || len(home.Addresses) != 1 || home.Addresses[0] != "198.51.0.10" {
		t.Errorf("home entry = %+v", home)
	}
	if home.LastChange == nil || !strings.HasSuffix(home.LastUpdate, "Z") {
		t.Errorf("home times = %q, %v", home.LastUpdate, home.LastChange)
	}
	if quiet.Hostname != "quiet.example.com" || quiet.Status != "nochg" || quiet.LastChange != nil {
		t.Errorf("quiet entry = %+v", quiet)
	}
	if strings.Contains(doc.Started, ".") || strings.Contains(home.LastUpdate, ".") {
		t.Errorf("times not in whole seconds: %q, %q", doc.Started, home.LastUpdate)
	}
	if !strings.Contains(rec.Body.String(), `"last_change":null`) {
		t.Errorf("last_change not null: %s", rec.Body.String())
	}
}

func TestStatusJSONEmpty(t *testing.T) {
	config, _ := metricsConfig(t)
	rec := statusRequest(t, Handler(config), "application/json")
	if !strings.Contains(rec.Body.String(), `"hostnames":[]`) {
		t.Fatalf("empty history not an empty list: %s", rec.Body.String())
	}
}

func TestStatusNegotiation(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	tests := []struct {
		accept string
		json   bool
	}{
		{"", false},
		{"text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8", false},
		{"*/*", false},
		{"application/json", true},
		{"Application/JSON; charset=utf-8", true},
		{"application/json, text/plain", true},
	}
	for _, test := range tests {
		rec := statusRequest(t, handler, test.accept)
		gotJSON := strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json")
		if gotJSON != test.json {
			t.Errorf("Accept %q: JSON = %v, want %v", test.accept, gotJSON, test.json)
		}
		if rec.Header().Get("Vary") != "Accept" {
			t.Errorf("Accept %q: Vary = %q", test.accept, rec.Header().Get("Vary"))
		}
	}
}

func TestMetricsConcurrentScrapes(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if resp := call(handler, "GET", "/metrics", "198.51.0.99:4711", true); resp.code != 200 {
				t.Errorf("scrape = %d", resp.code)
			}
		}()
	}
	wg.Wait()
}

func failingHandler(t *testing.T) (http.Handler, *providertest.Fake) {
	t.Helper()
	config, fake := metricsConfig(t)
	handler := Handler(config)
	const client = "198.51.0.99:4711"
	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::1", client, true)
	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Type == "AAAA" {
			return provider.Failure(failure.Timeout, errors.New("customer 12345: invalid key"))
		}
		return nil
	}
	resp := call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.20&myipv6=2a01:4f8::2", client, true)
	if !strings.HasPrefix(resp.body, "911 198.51.0.20,2a01:4f8::2") {
		t.Fatalf("router response = %q", resp.body)
	}
	return handler, fake
}

func TestStatusShowsCurrentFailure(t *testing.T) {
	handler, _ := failingHandler(t)
	page := statusRequest(t, handler, "").Body.String()
	for _, want := range []string{`class="why now"`, "IPv4 updated to 198.51.0.20", "IPv6 2a01:4f8::2 failed", "did not answer in time"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, secret := range []string{"12345", "invalid key"} {
		if strings.Contains(page, secret) {
			t.Errorf("page contains provider text %q", secret)
		}
	}
}

func TestStatusFailureJSON(t *testing.T) {
	handler, _ := failingHandler(t)
	body := statusRequest(t, handler, "application/json").Body.String()
	var doc struct {
		Hostnames []struct {
			LastFailure *struct {
				Time    string `json:"time"`
				Reason  string `json:"reason"`
				Message string `json:"message"`
				Records []struct {
					Type    string `json:"type"`
					Address string `json:"address"`
					Result  string `json:"result"`
				} `json:"records"`
			} `json:"last_failure"`
		} `json:"hostnames"`
	}
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, body)
	}
	f := doc.Hostnames[0].LastFailure
	if f == nil || f.Reason != "timeout" || f.Message == "" || !strings.HasSuffix(f.Time, "Z") {
		t.Fatalf("last_failure = %+v", f)
	}
	if !strings.Contains(body, `"records":[{"type":"A","address":"198.51.0.20","result":"changed"},{"type":"AAAA","address":"2a01:4f8::2","result":"failed"}]`) {
		t.Errorf("records not as specified: %s", body)
	}
	for _, secret := range []string{"12345", "invalid key"} {
		if strings.Contains(body, secret) {
			t.Errorf("JSON contains provider text %q", secret)
		}
	}
}

func TestStatusFailureAfterSuccess(t *testing.T) {
	handler, fake := failingHandler(t)
	fake.Hook = nil
	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.20&myipv6=2a01:4f8::2", "198.51.0.99:4711", true)
	page := statusRequest(t, handler, "").Body.String()
	if strings.Contains(page, `class="why now"`) || !strings.Contains(page, `class="why"`) || !strings.Contains(page, "last failure") {
		t.Errorf("failure after success not shown as a small line:\n%s", page)
	}
	if body := statusRequest(t, handler, "application/json").Body.String(); !strings.Contains(body, `"reason":"timeout"`) {
		t.Errorf("last_failure dropped after success: %s", body)
	}
}

func TestStatusAddressRejection(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=100.64.1.2", "198.51.0.99:4711", true)
	page := statusRequest(t, handler, "").Body.String()
	if !strings.Contains(page, "100.64.1.2") || !strings.Contains(page, "carrier-grade NAT") {
		t.Errorf("rejected address not explained:\n%s", page)
	}
	body := statusRequest(t, handler, "application/json").Body.String()
	if !strings.Contains(body, `"reason":"address_not_public"`) || !strings.Contains(body, `"records":[]`) {
		t.Errorf("JSON = %s", body)
	}
}

func TestStatusNoFailureIsNull(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", "198.51.0.99:4711", true)
	if body := statusRequest(t, handler, "application/json").Body.String(); !strings.Contains(body, `"last_failure":null`) {
		t.Errorf("JSON = %s", body)
	}
	if page := statusRequest(t, handler, "").Body.String(); strings.Contains(page, `class="why`) {
		t.Error("failure line shown without a failure")
	}
}

func TestEveryReasonHasAMessage(t *testing.T) {
	for _, r := range failure.Reasons {
		if _, ok := failureMessages[r]; !ok && r != failure.AddressNotPublic {
			t.Errorf("no message for %q", r)
		}
	}
}

func TestRootRedirectsToStatus(t *testing.T) {
	got := call(Handler(testConfig(providertest.NewFake(), "")), "GET", "/", "198.51.0.99:4711", false)
	if got.code != http.StatusFound || got.header.Get("Location") != "status" {
		t.Fatalf("GET / = %d, Location %q; want 302 to status", got.code, got.header.Get("Location"))
	}
}

// A router that sends IPv4 and IPv6 in separate requests must end up with
// both addresses on the status page and in its JSON, not only the family
// of the last request.
func TestStatusKeepsBothFamiliesFromSeparateRequests(t *testing.T) {
	config, _ := metricsConfig(t)
	handler := Handler(config)
	const client = "198.51.0.99:4711"
	if resp := call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", client, true); resp.code != 200 {
		t.Fatalf("IPv4 update: status %d, body %q", resp.code, resp.body)
	}
	if resp := call(handler, "GET", "/nic/update?hostname=home.example.com&myipv6=2a01:4f8::1", client, true); resp.code != 200 {
		t.Fatalf("IPv6 update: status %d, body %q", resp.code, resp.body)
	}

	var doc statusJSONDoc
	rec := statusRequest(t, handler, "application/json")
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if len(doc.Hostnames) != 1 {
		t.Fatalf("got %d hostnames, want 1: %s", len(doc.Hostnames), rec.Body.String())
	}
	want := []string{"198.51.0.10", "2a01:4f8::1"}
	if !slices.Equal(doc.Hostnames[0].Addresses, want) {
		t.Errorf("addresses = %v, want %v", doc.Hostnames[0].Addresses, want)
	}

	page := statusRequest(t, handler, "text/html").Body.String()
	for _, addr := range want {
		if !strings.Contains(page, addr) {
			t.Errorf("status page misses %s:\n%s", addr, page)
		}
	}
}
