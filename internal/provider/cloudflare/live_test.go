//go:build live

package cloudflare

import (
	"errors"
	"os"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

// TestLive runs against a real Cloudflare zone. It only runs with the build
// tag "live" and CLOUDFLARE_TEST_HOSTNAME set (mise run test:cloudflare),
// uses CLOUDFLARE_API_TOKEN and the optional CLOUDFLARE_ZONE_ID, and touches
// only that hostname, which must not have A or AAAA records yet.
func TestLive(t *testing.T) {
	name := os.Getenv("CLOUDFLARE_TEST_HOSTNAME")
	if name == "" {
		t.Skip("CLOUDFLARE_TEST_HOSTNAME is not set")
	}
	client, err := fromSettings(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}

	for _, recordType := range []string{"A", "AAAA"} {
		existing, err := client.Get(ctx, "", name, recordType)
		switch {
		case err == nil:
			t.Fatalf("%s already has a %s record (%s); use an unused test hostname", name, recordType, existing.Value)
		case !errors.Is(err, provider.ErrNotFound):
			t.Fatalf("checking for an existing %s record: %v", recordType, err)
		}
	}
	t.Cleanup(func() {
		for _, recordType := range []string{"A", "AAAA"} {
			if existing, err := client.Get(ctx, "", name, recordType); err == nil {
				if err := client.Delete(ctx, "", existing); err != nil {
					t.Errorf("cleanup of %s %s failed: %v", recordType, name, err)
				}
			}
		}
	})

	step := func(what string, record provider.Record, wantChanged bool) {
		t.Helper()
		changed, err := client.Upsert(ctx, "", record)
		if err != nil || changed != wantChanged {
			t.Fatalf("%s: changed=%v err=%v, want changed=%v", what, changed, err, wantChanged)
		}
		got, err := client.Get(ctx, "", name, record.Type)
		if err != nil || got.Value != record.Value || got.TTL != record.TTL {
			t.Fatalf("%s: record is %+v, %v", what, got, err)
		}
	}
	step("create A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, true)
	step("repeat A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, false)
	step("change A", provider.Record{Name: name, Type: "A", Value: "198.51.0.20", TTL: 120}, true)
	step("create AAAA", provider.Record{Name: name, Type: "AAAA", Value: "2a01:4f8::10", TTL: 60}, true)

	stale := provider.Record{Name: name, Type: "AAAA", Value: "2a01:4f8::99"}
	if err := client.Delete(ctx, "", stale); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("delete with stale value: %v, want ErrNotFound", err)
	}
	if err := client.Delete(ctx, "", provider.Record{Name: name, Type: "AAAA", Value: "2a01:4f8::10"}); err != nil {
		t.Fatalf("delete AAAA: %v", err)
	}
	if _, err := client.Get(ctx, "", name, "AAAA"); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("AAAA still present: %v", err)
	}
}
