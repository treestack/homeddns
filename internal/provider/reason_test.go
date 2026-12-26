package provider

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type apiErr struct{ code int }

func (e *apiErr) Error() string { return fmt.Sprintf("api error %d", e.code) }

func TestFailureKeepsTextAndChain(t *testing.T) {
	inner := &apiErr{code: 4013}
	err := Failure(RateLimited, fmt.Errorf("netcup login: %w", inner))
	if err.Error() != "netcup login: api error 4013" {
		t.Errorf("text = %q", err.Error())
	}
	var target *apiErr
	if !errors.As(err, &target) || target.code != 4013 {
		t.Error("wrapped error not reachable with errors.As")
	}
	if got := Classify(fmt.Errorf("update: %w", err)); got != RateLimited {
		t.Errorf("Classify(wrapped marked) = %q", got)
	}
	if Failure(CredentialsRejected, nil) != nil {
		t.Error("Failure(nil) is not nil")
	}
}

func TestClassifyTimeouts(t *testing.T) {
	if got := Classify(fmt.Errorf("upsert: %w", context.DeadlineExceeded)); got != Timeout {
		t.Errorf("deadline: %q", got)
	}

	stall := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-stall }))
	defer server.Close()
	defer close(stall)
	client := &http.Client{Timeout: 50 * time.Millisecond}
	_, err := client.Get(server.URL)
	if err == nil {
		t.Fatal("stalled request succeeded")
	}
	if got := Classify(err); got != Timeout {
		t.Errorf("client timeout: %q (%v)", got, err)
	}
}

func TestClassifyUnreachable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	_, err = http.Get("http://" + addr + "/")
	if err == nil {
		t.Fatal("request to closed port succeeded")
	}
	if got := Classify(err); got != Unreachable {
		t.Errorf("connection refused: %q (%v)", got, err)
	}
	if got := Classify(&net.DNSError{Err: "no such host", Name: "api.example", IsNotFound: true}); got != Unreachable {
		t.Errorf("DNS error: %q", got)
	}
}

func TestClassifyOther(t *testing.T) {
	if got := Classify(errors.New("HTTP 500")); got != Other {
		t.Errorf("unknown error: %q", got)
	}
	// A marked reason wins over a timeout further down the chain.
	if got := Classify(Failure(CredentialsRejected, context.DeadlineExceeded)); got != CredentialsRejected {
		t.Errorf("marked timeout: %q", got)
	}
}
