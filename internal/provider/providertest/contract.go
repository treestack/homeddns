package providertest

import (
	"context"
	"errors"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

// RunContract checks the behaviour every provider must have, using a
// fresh, empty zone "example.com" from newProvider.
func RunContract(t *testing.T, newProvider func(t *testing.T) provider.Provider) {
	t.Helper()
	ctx := context.Background()
	const zone, name = "example.com", "home.example.com"
	record := func(value string) provider.Record {
		return provider.Record{Name: name, Type: "A", Value: value, TTL: 60}
	}

	t.Run("get missing returns ErrNotFound", func(t *testing.T) {
		p := newProvider(t)
		if _, err := p.Get(ctx, zone, name, "A"); !errors.Is(err, provider.ErrNotFound) {
			t.Fatalf("Get missing: err = %v, want ErrNotFound", err)
		}
	})

	t.Run("upsert reports changes", func(t *testing.T) {
		p := newProvider(t)
		steps := []struct {
			value   string
			changed bool
		}{{"198.51.0.10", true}, {"198.51.0.10", false}, {"198.51.0.20", true}}
		for _, step := range steps {
			changed, err := p.Upsert(ctx, zone, record(step.value))
			if err != nil || changed != step.changed {
				t.Fatalf("Upsert(%s) = %v, %v; want changed=%v", step.value, changed, err, step.changed)
			}
		}
		got, err := p.Get(ctx, zone, name, "A")
		if err != nil || got.Value != "198.51.0.20" || got.Type != "A" || got.Name != name {
			t.Fatalf("Get after upsert = %+v, %v", got, err)
		}
		if _, err := p.Get(ctx, zone, name, "AAAA"); !errors.Is(err, provider.ErrNotFound) {
			t.Fatalf("Get other type: err = %v, want ErrNotFound", err)
		}
	})

	t.Run("delete is conditional", func(t *testing.T) {
		p := newProvider(t)
		if _, err := p.Upsert(ctx, zone, record("198.51.0.20")); err != nil {
			t.Fatal(err)
		}
		if err := p.Delete(ctx, zone, record("198.51.0.10")); !errors.Is(err, provider.ErrNotFound) {
			t.Fatalf("Delete with stale value: err = %v, want ErrNotFound", err)
		}
		if got, err := p.Get(ctx, zone, name, "A"); err != nil || got.Value != "198.51.0.20" {
			t.Fatalf("record changed by failed delete: %+v, %v", got, err)
		}
		if err := p.Delete(ctx, zone, record("198.51.0.20")); err != nil {
			t.Fatalf("Delete with current value: %v", err)
		}
		if _, err := p.Get(ctx, zone, name, "A"); !errors.Is(err, provider.ErrNotFound) {
			t.Fatalf("record still there after delete: err = %v", err)
		}
	})
}
