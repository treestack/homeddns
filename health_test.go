package main

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// healthEnv returns an env with only the given settings: no credentials and
// no provider, which the health command must not need.
func healthEnv(vars map[string]string) env {
	return env{ctx: context.Background(), stdout: &bytes.Buffer{}, getenv: func(n string) string { return vars[n] }}
}

func serverPort(t *testing.T, server *httptest.Server) string {
	t.Helper()
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return u.Port()
}

func healthServer(code int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(code)
	})
}

func TestHealthUp(t *testing.T) {
	server := httptest.NewServer(healthServer(http.StatusOK))
	defer server.Close()
	port := serverPort(t, server)

	if err := run(healthEnv(map[string]string{"PORT": port}), []string{"health"}); err != nil {
		t.Errorf("PORT: %v", err)
	}
	if err := run(healthEnv(nil), []string{"health", "--port", port}); err != nil {
		t.Errorf("--port: %v", err)
	}
}

func TestHealthTLSWithCertificateForAnotherName(t *testing.T) {
	// httptest's certificate is for example.com, not localhost.
	server := httptest.NewTLSServer(healthServer(http.StatusOK))
	defer server.Close()
	for _, ssl := range []string{"true", "1", "TRUE"} {
		if err := run(healthEnv(map[string]string{"PORT": serverPort(t, server), "SSL": ssl}), []string{"health"}); err != nil {
			t.Errorf("SSL=%s: %v", ssl, err)
		}
	}
}

func TestHealthUnhealthy(t *testing.T) {
	server := httptest.NewServer(healthServer(http.StatusInternalServerError))
	defer server.Close()
	var stderr bytes.Buffer
	err := run(healthEnv(map[string]string{"PORT": serverPort(t, server)}), []string{"health"})
	if code := exitCode(err, &stderr); code != 1 || !strings.Contains(stderr.String(), "500") {
		t.Fatalf("exit %d, stderr %q; want 1 naming the status", code, stderr.String())
	}
}

func TestHealthDown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	listener.Close()
	var stderr bytes.Buffer
	err = run(healthEnv(map[string]string{"PORT": port}), []string{"health"})
	if code := exitCode(err, &stderr); code != 1 || stderr.Len() == 0 {
		t.Fatalf("exit %d, stderr %q; want 1 with a reason", code, stderr.String())
	}
}

func TestHealthURL(t *testing.T) {
	tests := []struct {
		vars map[string]string
		flag int
		want string
	}{
		{nil, 0, "http://localhost:8053/health"},
		{map[string]string{"PORT": "9000"}, 0, "http://localhost:9000/health"},
		{map[string]string{"PORT": "9000"}, 9100, "http://localhost:9100/health"},
		{map[string]string{"SSL": "true"}, 0, "https://localhost:8053/health"},
		{map[string]string{"SSL": "false"}, 0, "http://localhost:8053/health"},
	}
	for _, test := range tests {
		got, err := healthURL(func(n string) string { return test.vars[n] }, test.flag)
		if err != nil || got != test.want {
			t.Errorf("%v, --port %d: %q, %v; want %q", test.vars, test.flag, got, err, test.want)
		}
	}
	for _, bad := range []map[string]string{{"PORT": "0"}, {"PORT": "abc"}, {"SSL": "yes"}} {
		if _, err := healthURL(func(n string) string { return bad[n] }, 0); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestHealthUsage(t *testing.T) {
	var stderr bytes.Buffer
	if code := exitCode(run(healthEnv(nil), []string{"health", "extra"}), &stderr); code != 2 {
		t.Errorf("extra argument: exit %d, want 2", code)
	}
	e := healthEnv(nil)
	if err := run(e, []string{"health", "--help"}); err != nil || !strings.Contains(e.stdout.(*bytes.Buffer).String(), "Check the local server") {
		t.Errorf("help: %v, %q", err, e.stdout.(*bytes.Buffer).String())
	}
}
