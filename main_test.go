package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
	"github.com/treestack/homeddns/internal/server"
)

type harness struct {
	env    env
	stdout *bytes.Buffer
	fake   *providertest.Fake
	served *server.Config
}

func newHarness(t *testing.T, vars map[string]string) *harness {
	t.Helper()
	logging.Init(io.Discard)
	t.Cleanup(func() { logging.Init(os.Stderr); logging.SetLevel("info") })

	h := &harness{stdout: &bytes.Buffer{}, fake: providertest.NewFake()}
	registry := provider.NewRegistry()
	registry.Register("fake", func(context.Context, provider.Settings) (provider.Provider, error) { return h.fake, nil })
	registry.Register("other", func(context.Context, provider.Settings) (provider.Provider, error) { return h.fake, nil })

	all := map[string]string{"AUTH_USERNAME": "u", "AUTH_PASSWORD": "p", "DNS_PROVIDER": "fake"}
	for k, v := range vars {
		all[k] = v
	}
	h.env = env{ctx: context.Background(), stdin: strings.NewReader(""), stdout: h.stdout, getenv: func(n string) string { return all[n] }, registry: registry}

	previous := serve
	serve = func(_ context.Context, cfg server.Config) error {
		h.served = &cfg
		return nil
	}
	t.Cleanup(func() { serve = previous })
	return h
}

func TestNoArgumentsRunsServer(t *testing.T) {
	h := newHarness(t, nil)
	if err := run(h.env, nil); err != nil {
		t.Fatal(err)
	}
	if h.served == nil || h.served.Port != 8053 || h.served.Service.Provider != h.fake {
		t.Fatalf("server not started with defaults: %+v", h.served)
	}
}

func TestPortFlagOverridesSetting(t *testing.T) {
	h := newHarness(t, map[string]string{"PORT": "8053"})
	if err := run(h.env, []string{"server", "--port", "9000"}); err != nil {
		t.Fatal(err)
	}
	if h.served.Port != 9000 {
		t.Fatalf("port = %d, want 9000", h.served.Port)
	}

	h = newHarness(t, map[string]string{"PORT": "8443"})
	run(h.env, []string{"server"})
	if h.served.Port != 8443 {
		t.Fatalf("port = %d, want 8443 from PORT", h.served.Port)
	}
}

func TestServerFlagsWithoutCommand(t *testing.T) {
	for _, args := range [][]string{{"--port", "9000"}, {"--port=9000"}, {"-port", "9000"}} {
		h := newHarness(t, nil)
		if err := run(h.env, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if h.served == nil || h.served.Port != 9000 {
			t.Fatalf("%v: server not started on port 9000", args)
		}
	}

	h := newHarness(t, nil)
	var stderr bytes.Buffer
	if code := exitCode(run(h.env, []string{"--bogus"}), &stderr); code != 2 || h.served != nil {
		t.Fatalf("--bogus: exit %d, served %v", code, h.served != nil)
	}

	h = newHarness(t, nil)
	if err := run(h.env, []string{"--list-providers"}); err != nil || h.served != nil || !strings.Contains(h.stdout.String(), "fake") {
		t.Fatalf("--list-providers: err %v, served %v, output %q", err, h.served != nil, h.stdout.String())
	}
}

func TestSummaryShowsPortFlag(t *testing.T) {
	h := newHarness(t, nil)
	var logs bytes.Buffer
	logging.Init(&logs)
	if err := run(h.env, []string{"server", "--port", "18053"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "msg=\"configuration loaded\"") || !strings.Contains(logs.String(), "port=18053") {
		t.Fatalf("summary does not name the --port value:\n%s", logs.String())
	}
}

func TestServerPassesSettings(t *testing.T) {
	h := newHarness(t, map[string]string{
		"DOMAIN": "example.com", "DNS_TTL": "120", "ALLOWED_HOSTNAMES": "home.example.com",
		"ALLOW_PRIVATE_IPS": "true", "CLEANUP_STALE_RECORD": "true", "TRUSTED_PROXIES": "10.0.0.0/8",
	})
	if err := run(h.env, []string{"server"}); err != nil {
		t.Fatal(err)
	}
	s := h.served.Service
	if s.Domain != "example.com" || s.TTL != 120 || len(h.served.Allowlist) != 1 || !s.AllowPrivateIPs || !s.CleanupStaleRecord ||
		len(h.served.TrustedProxies) != 1 || h.served.Username != "u" || h.served.Password != "p" {
		t.Fatalf("settings not passed: %+v %+v", h.served, s)
	}
}

func TestVersionWithoutSettings(t *testing.T) {
	h := newHarness(t, nil)
	h.env.getenv = func(string) string { return "" }
	if err := run(h.env, []string{"version"}); err != nil {
		t.Fatal(err)
	}
	if h.stdout.String() != "dev\n" {
		t.Fatalf("output = %q", h.stdout.String())
	}
}

func TestListProvidersWithoutSettings(t *testing.T) {
	h := newHarness(t, nil)
	h.env.getenv = func(string) string { return "" }
	if err := run(h.env, []string{"--list-providers"}); err != nil {
		t.Fatal(err)
	}
	if h.stdout.String() != "fake\nother\n" {
		t.Fatalf("output = %q", h.stdout.String())
	}
}

func TestBuildIncludesAllProviders(t *testing.T) {
	if got := strings.Join(provider.Default.List(), ","); got != "aws_route53,cloudflare,netcup_ccp" {
		t.Fatalf("providers = %s", got)
	}
}

func TestHelpWithoutSettings(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--help"}, "Commands:"},
		{[]string{"-h"}, "Commands:"},
		{[]string{"help"}, "Commands:"},
		{[]string{"help", "--help"}, "Commands:"},
		{[]string{"server", "--help"}, "--port N"},
		{[]string{"help", "server"}, "--port N"},
		{[]string{"update", "--help"}, "--type A|AAAA"},
		{[]string{"update", "home.example.com", "--help"}, "--type A|AAAA"},
		{[]string{"help", "update"}, "--type A|AAAA"},
		{[]string{"version", "--help"}, "Print the version"},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			h := newHarness(t, nil)
			h.env.getenv = func(string) string { t.Fatal("help read configuration"); return "" }
			var stderr bytes.Buffer
			if code := exitCode(run(h.env, test.args), &stderr); code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			if out := h.stdout.String(); !strings.Contains(out, test.want) || strings.Contains(out, "\x1b[") {
				t.Fatalf("unexpected help output %q", out)
			}
		})
	}
}

func TestErrorsAndExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		vars map[string]string
		code int
		msg  string
	}{
		{"unknown command", []string{"frobnicate"}, nil, 2, "unknown command"},
		{"unknown flag", []string{"--nope"}, nil, 2, "nope"},
		{"server extra argument", []string{"server", "extra"}, nil, 2, "no arguments"},
		{"update without hostname", []string{"update"}, nil, 2, "hostname"},
		{"update unsupported type", []string{"update", "home.example.com", "--type", "CNAME"}, nil, 2, "CNAME"},
		{"unknown provider", []string{"server"}, map[string]string{"DNS_PROVIDER": "unknown"}, 1, "unknown"},
		{"missing password", []string{"server"}, map[string]string{"AUTH_PASSWORD": ""}, 1, "AUTH_PASSWORD"},
		{"update missing domain", []string{"update", "home.example.com"}, nil, 1, "DOMAIN"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, test.vars)
			var stderr bytes.Buffer
			code := exitCode(run(h.env, test.args), &stderr)
			if code != test.code || !strings.Contains(stderr.String(), test.msg) {
				t.Fatalf("exit %d, stderr %q; want %d containing %q", code, stderr.String(), test.code, test.msg)
			}
		})
	}
}

func lookupService(t *testing.T, answers map[string]string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, answers[r.URL.Path])
	}))
	t.Cleanup(server.Close)
	previous := publicIPServices
	publicIPServices = map[string]string{"A": server.URL + "/v4", "AAAA": server.URL + "/v6"}
	t.Cleanup(func() { publicIPServices = previous })
}

func TestUpdateCommand(t *testing.T) {
	lookupService(t, map[string]string{"/v4": "198.51.0.10\n", "/v6": "2a01:4f8::10"})
	h := newHarness(t, map[string]string{"DOMAIN": "example.com", "DNS_TTL": "300"})

	if err := run(h.env, []string{"update", "home.example.com"}); err != nil {
		t.Fatal(err)
	}
	if r, ok := h.fake.Record("home.example.com", "A"); !ok || r.Value != "198.51.0.10" || r.TTL != 300 {
		t.Fatalf("A record = %+v, %v", r, ok)
	}
	if err := run(h.env, []string{"update", "--type", "aaaa", "home.example.com"}); err != nil {
		t.Fatal(err)
	}
	if r, ok := h.fake.Record("home.example.com", "AAAA"); !ok || r.Value != "2a01:4f8::10" {
		t.Fatalf("AAAA record = %+v, %v", r, ok)
	}
	if !h.fake.Closed() {
		t.Fatal("provider not closed")
	}
}

func TestUpdateWithoutCredentials(t *testing.T) {
	lookupService(t, map[string]string{"/v4": "198.51.0.10"})
	h := newHarness(t, map[string]string{"DOMAIN": "example.com", "AUTH_USERNAME": "", "AUTH_PASSWORD": ""})
	if err := run(h.env, []string{"update", "home.example.com"}); err != nil {
		t.Fatalf("update required credentials: %v", err)
	}
}

func TestUpdateRejectsWrongFamily(t *testing.T) {
	lookupService(t, map[string]string{"/v6": "198.51.0.10", "/v4": "not an address"})
	h := newHarness(t, map[string]string{"DOMAIN": "example.com"})
	if err := run(h.env, []string{"update", "home.example.com", "--type", "AAAA"}); err == nil {
		t.Fatal("IPv4 answer accepted for AAAA")
	}
	if err := run(h.env, []string{"update", "home.example.com"}); err == nil {
		t.Fatal("garbage answer accepted")
	}
	if len(h.fake.Calls()) != 0 {
		t.Fatalf("provider called: %v", h.fake.Calls())
	}
}

// TestEndToEnd runs the real HTTP server with the fake provider and talks
// to it over the network.
func TestEndToEnd(t *testing.T) {
	h := newHarness(t, map[string]string{"ALLOWED_HOSTNAMES": "home.example.com", "ALLOW_PRIVATE_IPS": "true"})
	serve = server.Run
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	ctx, cancel := context.WithCancel(context.Background())
	h.env.ctx = ctx
	done := make(chan error, 1)
	go func() { done <- run(h.env, []string{"server", "--port", strconv.Itoa(port)}) }()

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	get := func(path string, user, password string) (int, string) {
		req, _ := http.NewRequest("GET", base+path, nil)
		if user != "" {
			req.SetBasicAuth(user, password)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err.Error()
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if code, _ := get("/health", "", ""); code == 200 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}

	checks := []struct {
		path, password string
		code           int
		body           string
	}{
		{"/health", "", 200, "OK\n"},
		{"/nic/update?hostname=home.example.com&myip=198.51.0.10", "p", 200, "good 198.51.0.10\n"},
		{"/nic/update?hostname=home.example.com&myip=198.51.0.10", "p", 200, "nochg 198.51.0.10\n"},
		{"/home.example.com", "p", 200, "good\n"}, // client 127.0.0.1, allowed by ALLOW_PRIVATE_IPS
		{"/nic/update?hostname=nas.example.com", "p", 403, "nohost\n"},
		{"/nic/update?hostname=home.example.com", "wrong", 401, ""},
	}
	for _, c := range checks {
		user := ""
		if c.password != "" {
			user = "u"
		}
		code, body := get(c.path, user, c.password)
		if code != c.code || (c.body != "" && body != c.body) {
			t.Errorf("GET %s = %d %q, want %d %q", c.path, code, body, c.code, c.body)
		}
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("server returned %v", err)
	}
	if !h.fake.Closed() {
		t.Fatal("provider not closed on shutdown")
	}
}

func TestHashPassword(t *testing.T) {
	h := newHarness(t, nil)
	h.env.getenv = func(string) string { t.Fatal("hash-password read a setting"); return "" }
	h.env.stdin = strings.NewReader("s3cret\n")
	if err := run(h.env, []string{"hash-password"}); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(h.stdout.String())
	if !strings.HasPrefix(hash, "$2a$12$") {
		t.Fatalf("hash = %q, want a bcrypt hash with cost 12", hash)
	}
	client, err := auth.HashedClient("home", hash, nil)
	if err != nil || client.Cost() != 12 {
		t.Fatalf("hash not usable in CLIENTS_FILE: %v", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cret")) != nil {
		t.Fatal("hash does not verify the password")
	}

	for _, input := range []string{"", "\n"} {
		h := newHarness(t, nil)
		h.env.stdin = strings.NewReader(input)
		var stderr bytes.Buffer
		if code := exitCode(run(h.env, []string{"hash-password"}), &stderr); code != 2 || h.stdout.Len() != 0 {
			t.Fatalf("empty password %q: exit %d, output %q", input, code, h.stdout.String())
		}
	}

	h = newHarness(t, nil)
	if err := run(h.env, []string{"help", "hash-password"}); err != nil || !strings.Contains(h.stdout.String(), "CLIENTS_FILE") {
		t.Fatalf("help: %v %q", err, h.stdout.String())
	}
}
