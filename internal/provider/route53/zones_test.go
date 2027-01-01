package route53

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/provider"
)

var ctx = context.Background()

func TestZoneDiscovery(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZEXAMPLE", "example.com", false)
	api.addZone("ZPRIVATE", "example.com", true)
	api.addZone("ZDYN", "dyn.example.com", false)
	api.addZone("ZAMPLE", "ample.org", false)
	api.addZone("ZPRIVDYN", "home.dyn.example.com", true)
	client := newClient(api, "")

	tests := []struct{ name, want string }{
		{"home.dyn.example.com", "ZDYN"},  // longest public suffix, private exact match ignored
		{"dyn.example.com", "ZDYN"},       // zone apex
		{"home.example.com", "ZEXAMPLE"},  // public wins over private of the same name
		{"*.example.com", "ZEXAMPLE"},     // wildcard
		{"Home.Example.COM.", "ZEXAMPLE"}, // normalised
		{"a.b.c.dyn.example.com", "ZDYN"}, // deep names
	}
	for _, test := range tests {
		got, err := client.zoneFor(ctx, test.name)
		if err != nil || got != test.want {
			t.Errorf("zoneFor(%s) = %q, %v; want %s", test.name, got, err, test.want)
		}
	}

	for _, name := range []string{"home.example.org", "home.xample.org"} {
		if _, err := client.zoneFor(ctx, name); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("zoneFor(%s) error = %v, want naming the hostname", name, err)
		}
	}
	if api.pageSize >= len(api.zones) {
		t.Fatal("test must span several pages")
	}
}

func TestZoneCache(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZEXAMPLE", "example.com", false)
	client := newClient(api, "")

	client.zoneFor(ctx, "home.example.com")
	calls := api.listCount()
	client.zoneFor(ctx, "home.example.com")
	if api.listCount() != calls {
		t.Fatalf("zones listed again for a cached hostname")
	}

	if _, err := client.zoneFor(ctx, "home.example.org"); err == nil {
		t.Fatal("unknown zone found")
	}
	api.addZone("ZORG", "example.org", false)
	if got, err := client.zoneFor(ctx, "home.example.org"); err != nil || got != "ZORG" {
		t.Fatalf("zone created later not found: %q, %v", got, err)
	}
}

func TestZoneCacheConcurrent(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZEXAMPLE", "example.com", false)
	client := newClient(api, "")
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got, err := client.zoneFor(ctx, "home.example.com"); err != nil || got != "ZEXAMPLE" {
				t.Errorf("zoneFor = %q, %v", got, err)
			}
		}()
	}
	wg.Wait()
}

func TestFixedZoneSkipsListing(t *testing.T) {
	api := newFakeAPI()
	client := newClient(api, "/hostedzone/Z0123456789ABC")
	got, err := client.zoneFor(ctx, "home.example.com")
	if err != nil || got != "Z0123456789ABC" || api.listCount() != 0 {
		t.Fatalf("zone = %q, err = %v, listings = %d", got, err, api.listCount())
	}
}

// Route53 allows several public hosted zones of one name. Picking one of
// them at random succeeds while the records go into a zone that may not
// be the delegated one, so discovery must refuse instead.
func TestSeveralPublicZonesOfOneNameFail(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZOLD", "example.com", false)
	api.addZone("ZNEW", "example.com", false)

	client := newClient(api, "")
	_, err := client.zoneFor(ctx, "home.example.com")
	if err == nil {
		t.Fatal("zoneFor succeeded, want an error about the ambiguous zone")
	}
	for _, want := range []string{"home.example.com", "example.com", "ZOLD", "ZNEW", "ROUTE53_ZONE_ID"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
	if got := provider.Classify(err); got != failure.ZoneNotFound {
		t.Errorf("classified %q, want %q", got, failure.ZoneNotFound)
	}
	if _, cached := client.zones["home.example.com"]; cached {
		t.Error("the failed lookup was cached")
	}
}

func TestAmbiguityBelowTheLongestMatchIsIgnored(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZOLD", "example.com", false)
	api.addZone("ZNEW", "example.com", false)
	api.addZone("ZDYN", "dyn.example.com", false)

	got, err := newClient(api, "").zoneFor(ctx, "home.dyn.example.com")
	if err != nil || got != "ZDYN" {
		t.Fatalf("zoneFor = %q, %v; want ZDYN", got, err)
	}
}

func TestPrivateZoneOfTheSameNameIsNoAmbiguity(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZPUBLIC", "example.com", false)
	api.addZone("ZPRIVATE", "example.com", true)

	got, err := newClient(api, "").zoneFor(ctx, "home.example.com")
	if err != nil || got != "ZPUBLIC" {
		t.Fatalf("zoneFor = %q, %v; want ZPUBLIC", got, err)
	}
}

func TestFixedZoneIgnoresAmbiguity(t *testing.T) {
	api := newFakeAPI()
	api.addZone("ZOLD", "example.com", false)
	api.addZone("ZNEW", "example.com", false)

	got, err := newClient(api, "ZCHOSEN").zoneFor(ctx, "home.example.com")
	if err != nil || got != "ZCHOSEN" {
		t.Fatalf("zoneFor = %q, %v; want ZCHOSEN", got, err)
	}
}
