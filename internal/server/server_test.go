package server

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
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
	"strings"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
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
		Allowlist:      hostname.ParseAllowlist(allow),
		TrustedProxies: proxies,
		Service: &update.Service{
			Provider: fake,
			TTL:      60,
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
		{"path update", "GET", "/home.example.com", client, true, nil, "", 200, "good\n", "A 198.51.0.99"},
		{"path update with myip", "GET", "/home.example.com?myip=198.51.0.10", client, true, nil, "", 200, "good\n", "A 198.51.0.10"},
		{"path encoded wildcard", "GET", "/%2A.example.com", client, true, nil, "", 200, "good\n", "wildcard A 198.51.0.99"},
		{"path nochg", "GET", "/home.example.com", client, true,
			[]provider.Record{{Name: "home.example.com", Type: "A", Value: "198.51.0.99"}}, "", 200, "nochg\n", "A 198.51.0.99"},
		{"missing hostname", "GET", "/nic/update", client, true, nil, "", 200, "notfqdn\n", ""},
		{"root path", "GET", "/", client, true, nil, "", 200, "notfqdn\n", ""},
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

func TestProviderFailureResponse(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	fake.Hook = func(context.Context, string, provider.Record) error { return errors.New("down") }
	handler := Handler(testConfig(fake, ""))
	if got := call(handler, "GET", "/nic/update?hostname=home.example.com&myip=198.51.0.10", "198.51.0.99:1", true); got.body != "911 198.51.0.10\n" {
		t.Fatalf("standard body = %q", got.body)
	}
	if got := call(handler, "GET", "/home.example.com?myip=198.51.0.10", "198.51.0.99:1", true); got.body != "911\n" {
		t.Fatalf("path body = %q", got.body)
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

func TestClientsHaveTheirOwnHostnames(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	t.Cleanup(func() { logging.Init(os.Stderr) })

	fake := providertest.NewFake()
	cfg := testConfig(fake, "home.example.com")
	cfg.Clients = []auth.Client{auth.PlainClient("office", "office-pw", hostname.ParseAllowlist("office.example.com"))}
	handler := Handler(cfg)

	request := func(user, password, name string) response {
		req := httptest.NewRequest("GET", "/nic/update?hostname="+name+"&myip=198.51.0.10", nil)
		req.RemoteAddr = "198.51.0.99:4711"
		req.SetBasicAuth(user, password)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return response{rec.Code, rec.Body.String(), rec.Header()}
	}

	if got := request("office", "office-pw", "office.example.com"); got.code != 200 || got.body != "good 198.51.0.10\n" {
		t.Fatalf("office own hostname: %d %q", got.code, got.body)
	}
	if got := request("office", "office-pw", "home.example.com"); got.code != 403 || got.body != "nohost\n" {
		t.Fatalf("office foreign hostname: %d %q", got.code, got.body)
	}
	if got := request("dyndns", "pw", "office.example.com"); got.code != 403 {
		t.Fatalf("AUTH_USERNAME client foreign hostname: %d %q", got.code, got.body)
	}
	if got := request("dyndns", "pw", "home.example.com"); got.code != 200 {
		t.Fatalf("AUTH_USERNAME client own hostname: %d %q", got.code, got.body)
	}
	out := logs.String()
	if !strings.Contains(out, `msg=updated user=office hostname=office.example.com`) ||
		!strings.Contains(out, `msg="hostname not allowed" user=office hostname=home.example.com`) ||
		!strings.Contains(out, `msg=updated user=dyndns hostname=home.example.com`) {
		t.Fatalf("log lines do not name the client:\n%s", out)
	}
}
