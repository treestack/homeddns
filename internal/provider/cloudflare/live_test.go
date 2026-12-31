//go:build live

package cloudflare

import (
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
	name = normalizeName(name)

	// liveRecords returns the records of the test hostname and type.
	liveRecords := func(recordType string) []dnsRecord {
		t.Helper()
		_, records, err := client.lookup(ctx, name, recordType)
		if err != nil {
			t.Fatalf("reading the %s records: %v", recordType, err)
		}
		return records
	}
	for _, recordType := range []string{"A", "AAAA"} {
		if existing := liveRecords(recordType); len(existing) > 0 {
			t.Fatalf("%s already has a %s record (%s); use an unused test hostname", name, recordType, existing[0].Content)
		}
	}
	t.Cleanup(func() {
		for _, recordType := range []string{"A", "AAAA"} {
			zoneID, records, err := client.lookup(ctx, name, recordType)
			if err != nil {
				t.Errorf("cleanup: reading the %s records of %s: %v", recordType, name, err)
				continue
			}
			var b batch
			for _, r := range records {
				b.Deletes = append(b.Deletes, recordID{r.ID})
			}
			if len(b.Deletes) > 0 {
				if err := client.applyBatch(ctx, zoneID, b); err != nil {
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
		got := liveRecords(record.Type)
		if len(got) != 1 || got[0].Content != record.Value || got[0].TTL != record.TTL {
			t.Fatalf("%s: records are %+v", what, got)
		}
	}
	step("create A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, true)
	step("repeat A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, false)
	step("change A", provider.Record{Name: name, Type: "A", Value: "198.51.0.20", TTL: 120}, true)
	step("create AAAA", provider.Record{Name: name, Type: "AAAA", Value: "2a01:4f8::10", TTL: 60}, true)
	if got := liveRecords("A"); len(got) != 1 || got[0].Content != "198.51.0.20" {
		t.Fatalf("A records after the AAAA update: %+v", got)
	}
}
