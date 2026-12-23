package cloudflare

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
)

var ctx = context.Background()

const zoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// testClient returns a client with zone discovery against a fake API that
// has the zone example.com.
func testClient(t *testing.T) (*Client, *fakeAPI) {
	t.Helper()
	api, server := newFakeAPI(t)
	api.addZone(zoneID, "example.com")
	return newClient(server.URL, testToken, "", server.Client()), api
}

func record(value string) provider.Record {
	return provider.Record{Name: "home.example.com", Type: "A", Value: value, TTL: 60}
}

func contents(records []dnsRecord) []string {
	result := make([]string, len(records))
	for i, r := range records {
		result[i] = r.Content
	}
	return result
}

func TestContract(t *testing.T) {
	providertest.RunContract(t, func(t *testing.T) provider.Provider {
		client, _ := testClient(t)
		return client
	})
}

func TestRegistered(t *testing.T) {
	if !slices.Contains(provider.Default.List(), Name) {
		t.Fatalf("providers = %v, want %s", provider.Default.List(), Name)
	}
}

func TestMissingToken(t *testing.T) {
	_, err := fromSettings(func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "CLOUDFLARE_API_TOKEN") {
		t.Fatalf("err = %v, want an error naming CLOUDFLARE_API_TOKEN", err)
	}
}

func TestFixedZoneSkipsDiscovery(t *testing.T) {
	api, server := newFakeAPI(t)
	api.addZone(zoneID, "example.com")
	client := newClient(server.URL, testToken, " "+zoneID+" ", server.Client())
	if _, err := client.Upsert(ctx, "", record("198.51.0.10")); err != nil {
		t.Fatal(err)
	}
	if api.zoneCalls != 0 {
		t.Fatalf("zones listed %d times with a fixed zone", api.zoneCalls)
	}
	if got := contents(api.all(zoneID, "home.example.com", "A")); !slices.Equal(got, []string{"198.51.0.10"}) {
		t.Fatalf("records = %v", got)
	}
}

func TestZoneDiscovery(t *testing.T) {
	client, api := testClient(t)
	api.addZone("dynzone", "dyn.example.com")

	if _, err := client.Upsert(ctx, "example.com", provider.Record{Name: "a.dyn.example.com", Type: "A", Value: "198.51.0.10", TTL: 60}); err != nil {
		t.Fatal(err)
	}
	if got := contents(api.all("dynzone", "a.dyn.example.com", "A")); !slices.Equal(got, []string{"198.51.0.10"}) {
		t.Fatalf("record not in the delegated zone: %v", got)
	}

	// Cached: no further zone listing for the same hostname.
	calls := api.zoneCalls
	if _, err := client.Get(ctx, "", "A.Dyn.Example.com.", "A"); err != nil {
		t.Fatal(err)
	}
	if api.zoneCalls != calls {
		t.Fatalf("zone looked up again: %d calls, want %d", api.zoneCalls, calls)
	}
}

func TestNoZone(t *testing.T) {
	client, api := testClient(t)
	_, err := client.Get(ctx, "", "home.example.org", "A")
	if err == nil || !strings.Contains(err.Error(), "home.example.org") || errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("err = %v, want an error naming the hostname", err)
	}
	// Failures are not cached.
	calls := api.zoneCalls
	api.addZone("orgzone", "example.org")
	if _, err := client.Get(ctx, "", "home.example.org", "A"); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("after adding the zone: err = %v, want ErrNotFound", err)
	}
	if api.zoneCalls == calls {
		t.Fatal("failed lookup was cached")
	}
}

func TestGet(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 300})
	api.add(zoneID, dnsRecord{Type: "AAAA", Name: "proxied.example.com", Content: "2a01:4f8::10", TTL: 1, Proxied: true})

	got, err := client.Get(ctx, "", "home.example.com", "a")
	if err != nil || got.Value != "198.51.0.10" || got.TTL != 300 || got.Type != "A" || got.Name != "home.example.com" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	got, err = client.Get(ctx, "", "proxied.example.com", "AAAA")
	if err != nil || got.TTL != 0 {
		t.Fatalf("proxied Get = %+v, %v; want TTL 0", got, err)
	}
}

func TestGetPaged(t *testing.T) {
	client, api := testClient(t)
	api.pageSize = 1
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 60})
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.11", TTL: 60})
	if _, err := client.Upsert(ctx, "", record("198.51.0.12")); err != nil {
		t.Fatal(err)
	}
	if got := contents(api.all(zoneID, "home.example.com", "A")); !slices.Equal(got, []string{"198.51.0.12"}) {
		t.Fatalf("records on later pages not replaced: %v", got)
	}
}

func TestUpsertUnchanged(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "AAAA", Name: "home.example.com", Content: "2a01:4f8::10", TTL: 60})
	api.add(zoneID, dnsRecord{Type: "A", Name: "proxied.example.com", Content: "198.51.0.10", TTL: 1, Proxied: true})

	// Same address in another spelling.
	changed, err := client.Upsert(ctx, "", provider.Record{Name: "home.example.com", Type: "AAAA", Value: "2a01:04f8:0:0::10", TTL: 60})
	if err != nil || changed {
		t.Fatalf("Upsert = %v, %v; want unchanged", changed, err)
	}
	changed, err = client.Upsert(ctx, "", provider.Record{Name: "proxied.example.com", Type: "A", Value: "198.51.0.10", TTL: 60})
	if err != nil || changed {
		t.Fatalf("proxied Upsert = %v, %v; want unchanged", changed, err)
	}
	if len(api.batches) != 0 {
		t.Fatalf("%d batches sent for unchanged records", len(api.batches))
	}
}

func TestUpsertNewRecord(t *testing.T) {
	client, api := testClient(t)
	if changed, err := client.Upsert(ctx, "", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10"}); err != nil || !changed {
		t.Fatalf("Upsert = %v, %v", changed, err)
	}
	got := api.all(zoneID, "home.example.com", "A")
	if len(got) != 1 || got[0].Content != "198.51.0.10" || got[0].TTL != defaultTTL || got[0].Proxied {
		t.Fatalf("records = %+v, want one unproxied record with TTL %d", got, defaultTTL)
	}
}

func TestUpsertTTLChange(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 300})
	if changed, err := client.Upsert(ctx, "", record("198.51.0.10")); err != nil || !changed {
		t.Fatalf("Upsert = %v, %v; want changed for a new TTL", changed, err)
	}
	if got := api.all(zoneID, "home.example.com", "A"); len(got) != 1 || got[0].TTL != 60 {
		t.Fatalf("records = %+v", got)
	}
}

func TestUpsertReplacesSeveralInOneBatch(t *testing.T) {
	client, api := testClient(t)
	first := api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 60})
	second := api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.11", TTL: 60})
	other := api.add(zoneID, dnsRecord{Type: "AAAA", Name: "home.example.com", Content: "2a01:4f8::10", TTL: 60})

	if changed, err := client.Upsert(ctx, "", record("198.51.0.12")); err != nil || !changed {
		t.Fatalf("Upsert = %v, %v", changed, err)
	}
	if len(api.batches) != 1 {
		t.Fatalf("%d batches, want 1", len(api.batches))
	}
	b := api.batches[0]
	if len(b.Deletes) != 2 || b.Deletes[0].ID != first || b.Deletes[1].ID != second || len(b.Posts) != 1 {
		t.Fatalf("batch = %+v", b)
	}
	if got := contents(api.all(zoneID, "home.example.com", "A")); !slices.Equal(got, []string{"198.51.0.12"}) {
		t.Fatalf("A records = %v", got)
	}
	if got := api.all(zoneID, "home.example.com", "AAAA"); len(got) != 1 || got[0].ID != other {
		t.Fatalf("AAAA record touched: %+v", got)
	}
}

func TestUpsertKeepsProxyCommentAndTags(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 1, Proxied: true,
		Comment: "router", Tags: []string{"home:yes"}})
	if _, err := client.Upsert(ctx, "", record("198.51.0.20")); err != nil {
		t.Fatal(err)
	}
	got := api.all(zoneID, "home.example.com", "A")
	if len(got) != 1 || !got[0].Proxied || got[0].TTL != autoTTL || got[0].Comment != "router" || !slices.Equal(got[0].Tags, []string{"home:yes"}) {
		t.Fatalf("records = %+v, want proxied with TTL 1, comment and tags kept", got)
	}
}

func TestDeleteOneOfSeveral(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 60})
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.11", TTL: 60})
	if err := client.Delete(ctx, "", record("198.51.0.10")); err != nil {
		t.Fatal(err)
	}
	if got := contents(api.all(zoneID, "home.example.com", "A")); !slices.Equal(got, []string{"198.51.0.11"}) {
		t.Fatalf("records = %v", got)
	}
}

func TestDeleteDoesNotRemoveNewerUpdate(t *testing.T) {
	client, api := testClient(t)
	api.add(zoneID, dnsRecord{Type: "A", Name: "home.example.com", Content: "198.51.0.10", TTL: 60})
	other, _ := testClient(t)
	other.base, other.http = client.base, client.http
	api.beforeBatch = func() {
		api.beforeBatch = nil
		if _, err := other.Upsert(ctx, "", record("198.51.0.30")); err != nil {
			t.Error(err)
		}
	}

	err := client.Delete(ctx, "", record("198.51.0.10"))
	if err == nil || errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("Delete = %v, want a failed delete", err)
	}
	if got := contents(api.all(zoneID, "home.example.com", "A")); !slices.Equal(got, []string{"198.51.0.30"}) {
		t.Fatalf("records = %v, want the newer update kept", got)
	}
}

func TestAPIErrors(t *testing.T) {
	client, api := testClient(t)
	api.failBatch = &apiError{Code: 9021, Message: "TTL must be between 60 and 86400 seconds"}
	_, err := client.Upsert(ctx, "", record("198.51.0.10"))
	if err == nil || !strings.Contains(err.Error(), "9021 TTL must be between") || !strings.Contains(err.Error(), "home.example.com") {
		t.Fatalf("err = %v, want Cloudflare's code and message with the hostname", err)
	}
}

func TestTokenNeverInErrorsOrLogs(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	logging.SetLevel("debug")
	t.Cleanup(func() { logging.Init(os.Stdout); logging.SetLevel("info") })

	_, server := newFakeAPI(t)
	client := newClient(server.URL, "wrong-"+testToken, zoneID, server.Client())
	_, err := client.Upsert(ctx, "", record("198.51.0.10"))
	if err == nil || !strings.Contains(err.Error(), "Authentication error") {
		t.Fatalf("err = %v, want the authentication error", err)
	}
	slog.Error("update failed", "error", err.Error())
	if strings.Contains(err.Error(), testToken) || strings.Contains(logs.String(), testToken) {
		t.Fatal("token appears in the error or the log")
	}
}

func TestCloseSendsNothing(t *testing.T) {
	client, api := testClient(t)
	client.http = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("request sent on Close")
		return nil, errors.New("unexpected")
	})}
	if err := client.Close(ctx); err != nil || api.zoneCalls+api.recordCalls != 0 {
		t.Fatalf("Close = %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
