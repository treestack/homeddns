package route53

import (
	"context"
	"strings"
	"sync"
	"testing"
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
