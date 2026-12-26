package cloudflare

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

func TestClassifiedFailures(t *testing.T) {
	_, server := newFakeAPI(t)
	wrongToken := newClient(server.URL, "wrong-"+testToken, zoneID, server.Client())
	_, err := wrongToken.Upsert(ctx, "", record("198.51.0.10"))
	if got := provider.Classify(err); got != provider.CredentialsRejected {
		t.Errorf("wrong token: %q (%v)", got, err)
	}

	for status, want := range map[int]provider.Reason{
		http.StatusUnauthorized:        provider.CredentialsRejected,
		http.StatusForbidden:           provider.CredentialsRejected,
		http.StatusTooManyRequests:     provider.RateLimited,
		http.StatusInternalServerError: provider.Other,
	} {
		limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			w.Write([]byte(`{"success":false,"errors":[{"code":1,"message":"secret detail"}],"result":null}`))
		}))
		client := newClient(limited.URL, testToken, zoneID, limited.Client())
		_, err := client.Upsert(ctx, "", record("198.51.0.10"))
		if got := provider.Classify(err); got != want {
			t.Errorf("HTTP %d: %q (%v)", status, got, err)
		}
		limited.Close()
	}

	client, _ := testClient(t)
	_, err = client.Upsert(ctx, "", provider.Record{Name: "home.other.org", Type: "A", Value: "198.51.0.10", TTL: 60})
	if got := provider.Classify(err); got != provider.ZoneNotFound {
		t.Errorf("no zone: %q (%v)", got, err)
	}
}
