package providertest

import (
	"context"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

// RunContract checks the behaviour every provider must have, using a
// fresh, empty zone "example.com" from newProvider. Providers check the
// records their API holds in their own tests.
func RunContract(t *testing.T, newProvider func(t *testing.T) provider.Provider) {
	t.Helper()
	ctx := context.Background()
	const zone, name = "example.com", "home.example.com"

	t.Run("upsert reports changes", func(t *testing.T) {
		p := newProvider(t)
		steps := []struct {
			recordType, value string
			changed           bool
		}{
			{"A", "198.51.0.10", true},
			{"A", "198.51.0.10", false},
			{"A", "198.51.0.20", true},
			// The other family is a separate record and leaves A alone.
			{"AAAA", "2a01:4f8::10", true},
			{"A", "198.51.0.20", false},
			{"AAAA", "2a01:4f8::10", false},
		}
		for _, step := range steps {
			record := provider.Record{Name: name, Type: step.recordType, Value: step.value, TTL: 60}
			changed, err := p.Upsert(ctx, zone, record)
			if err != nil || changed != step.changed {
				t.Fatalf("Upsert(%s %s) = %v, %v; want changed=%v", step.recordType, step.value, changed, err, step.changed)
			}
		}
	})
	t.Run("same address in another spelling is unchanged", func(t *testing.T) {
		p := newProvider(t)
		// A record written by hand, or returned by the DNS service, may
		// spell the address differently than HomeDDNS does.
		const expanded, compact = "2a01:4f8:0:0:0:0:0:10", "2a01:4f8::10"
		if changed, err := p.Upsert(ctx, zone, provider.Record{Name: name, Type: "AAAA", Value: expanded, TTL: 60}); err != nil || !changed {
			t.Fatalf("Upsert(AAAA %s) = %v, %v; want changed=true", expanded, changed, err)
		}
		if changed, err := p.Upsert(ctx, zone, provider.Record{Name: name, Type: "AAAA", Value: compact, TTL: 60}); err != nil || changed {
			t.Fatalf("Upsert(AAAA %s) = %v, %v; want changed=false", compact, changed, err)
		}
	})
}
