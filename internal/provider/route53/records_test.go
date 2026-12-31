package route53

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"

	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
	"github.com/treestack/homeddns/internal/update"
)

func testClient() (*Client, *fakeAPI) {
	api := newFakeAPI()
	api.addZone("ZEXAMPLE", "example.com", false)
	return newClient(api, ""), api
}

func record(name, recordType, value string, ttl int) provider.Record {
	return provider.Record{Name: name, Type: recordType, Value: value, TTL: ttl}
}

func TestContract(t *testing.T) {
	providertest.RunContract(t, func(*testing.T) provider.Provider {
		client, _ := testClient()
		return client
	})
}

func TestGet(t *testing.T) {
	client, api := testClient()
	api.addSet("ZEXAMPLE", "*.example.com", "A", 300, "198.51.0.10", "198.51.0.11")
	api.addSet("ZEXAMPLE", "home2.example.com", "A", 60, "198.51.0.20")

	got, err := client.Get(ctx, "example.com", "*.example.com", "A")
	if err != nil || got.Value != "198.51.0.10" || got.TTL != 300 || got.Type != "A" || got.Name != "*.example.com" {
		t.Fatalf("wildcard Get = %+v, %v", got, err)
	}
	if _, err := client.Get(ctx, "example.com", "home.example.com", "A"); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("neighbouring record returned: %v", err)
	}
	if _, err := client.Get(ctx, "example.com", "*.example.com", "AAAA"); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("other type returned: %v", err)
	}
}

func TestGetRefusesAliasRecords(t *testing.T) {
	client, api := testClient()
	api.addSet("ZEXAMPLE", "home.example.com", "A", 0)
	api.sets["ZEXAMPLE"][0].AliasTarget = &types.AliasTarget{DNSName: aws.String("lb.example.net.")}
	if _, err := client.Upsert(ctx, "example.com", record("home.example.com", "A", "198.51.0.10", 60)); err == nil || errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("alias record overwritten: %v", err)
	}
	if len(api.sentChanges()) != 0 {
		t.Fatal("change sent for an alias record")
	}
}

func TestUpsert(t *testing.T) {
	tests := []struct {
		name     string
		existing []string // values of the existing A set, nil for none
		ttl      int64
		changed  bool
	}{
		{"new record", nil, 0, true},
		{"unchanged", []string{"198.51.0.10"}, 60, false},
		{"value changed", []string{"198.51.0.9"}, 60, true},
		{"ttl changed", []string{"198.51.0.10"}, 300, true},
		{"round robin replaced", []string{"198.51.0.10", "198.51.0.11"}, 60, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, api := testClient()
			if test.existing != nil {
				api.addSet("ZEXAMPLE", "home.example.com", "A", test.ttl, test.existing...)
			}
			changed, err := client.Upsert(ctx, "example.com", record("home.example.com", "A", "198.51.0.10", 60))
			if err != nil || changed != test.changed {
				t.Fatalf("Upsert = %v, %v; want changed=%v", changed, err, test.changed)
			}
			sent := api.sentChanges()
			if !test.changed {
				if len(sent) != 0 {
					t.Fatalf("change sent for an unchanged record: %+v", sent)
				}
				return
			}
			if len(sent) != 1 || sent[0].Action != types.ChangeActionUpsert {
				t.Fatalf("sent %+v, want one UPSERT", sent)
			}
			set := sent[0].ResourceRecordSet
			if aws.ToString(set.Name) != "home.example.com." || aws.ToInt64(set.TTL) != 60 || !slices.Equal(values(set), []string{"198.51.0.10"}) {
				t.Fatalf("UPSERT set = %s ttl %d values %v", aws.ToString(set.Name), aws.ToInt64(set.TTL), values(set))
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		existing  []string
		remaining []string // nil: set deleted
		notFound  bool
	}{
		{"single value", []string{"198.51.0.10"}, nil, false},
		{"value gone", []string{"198.51.0.20"}, []string{"198.51.0.20"}, true},
		{"multi value", []string{"198.51.0.10", "198.51.0.11"}, []string{"198.51.0.11"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, api := testClient()
			api.addSet("ZEXAMPLE", "home.example.com", "A", 300, test.existing...)
			err := client.Delete(ctx, "example.com", record("home.example.com", "A", "198.51.0.10", 0))
			if test.notFound != errors.Is(err, provider.ErrNotFound) || (!test.notFound && err != nil) {
				t.Fatalf("Delete = %v, want notFound=%v", err, test.notFound)
			}
			vals, ttl, ok := api.set("ZEXAMPLE", "home.example.com", "A")
			if test.remaining == nil {
				if ok {
					t.Fatalf("set still exists: %v", vals)
				}
				return
			}
			if !ok || !slices.Equal(vals, test.remaining) || ttl != 300 {
				t.Fatalf("remaining = %v ttl %d, want %v ttl 300", vals, ttl, test.remaining)
			}
		})
	}
}

func TestDeleteDoesNotOverwriteConcurrentChange(t *testing.T) {
	client, api := testClient()
	api.addSet("ZEXAMPLE", "home.example.com", "A", 300, "198.51.0.10", "198.51.0.11")
	// Another update replaces the set after the delete has read it.
	api.beforeChange = func() {
		api.beforeChange = nil
		if _, err := client.Upsert(ctx, "example.com", record("home.example.com", "A", "198.51.0.30", 60)); err != nil {
			t.Errorf("concurrent update: %v", err)
		}
	}
	err := client.Delete(ctx, "example.com", record("home.example.com", "A", "198.51.0.10", 0))
	if err == nil || errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("Delete = %v, want a failed change", err)
	}
	if vals, ttl, _ := api.set("ZEXAMPLE", "home.example.com", "A"); !slices.Equal(vals, []string{"198.51.0.30"}) || ttl != 60 {
		t.Fatalf("set = %v ttl %d, want the concurrent update kept", vals, ttl)
	}
}

func TestAPIErrorsNameOperationAndHostname(t *testing.T) {
	client, api := testClient()
	api.changeErr = errors.New("AccessDenied: not authorized to perform route53:ChangeResourceRecordSets")
	_, err := client.Upsert(ctx, "example.com", record("home.example.com", "A", "198.51.0.10", 60))
	if err == nil || !strings.Contains(err.Error(), "home.example.com") || !strings.Contains(err.Error(), "AccessDenied") {
		t.Fatalf("err = %v", err)
	}
}

// TestUpdateCore runs the HomeDDNS update flow against this provider.
func TestUpdateCore(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	t.Cleanup(func() { logging.Init(os.Stderr) })

	client, api := testClient()
	api.addSet("ZEXAMPLE", "home.example.com", "A", 60, "198.51.0.10")
	service := &update.Service{Provider: client, TTL: 60}

	result := service.Apply(ctx, update.Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"})
	if result.Status != update.Good || result.AddressList() != "198.51.0.10,2a01:4f8::10" {
		t.Fatalf("dual stack = %s %s", result.Status, result.AddressList())
	}
	result = service.Apply(ctx, update.Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"})
	if result.Status != update.NoChange {
		t.Fatalf("repeat = %s, want nochg", result.Status)
	}

	// IPv6 only: the A record stays.
	result = service.Apply(ctx, update.Input{Hostname: "home.example.com", MyIPv6: "2a01:4f8::20"})
	if result.Status != update.Good {
		t.Fatalf("ipv6 update = %s\n%s", result.Status, logs.String())
	}
	if vals, _, _ := api.set("ZEXAMPLE", "home.example.com", "A"); !slices.Equal(vals, []string{"198.51.0.10"}) {
		t.Fatalf("A = %v, want it unchanged", vals)
	}
	if vals, _, _ := api.set("ZEXAMPLE", "home.example.com", "AAAA"); !slices.Equal(vals, []string{"2a01:4f8::20"}) {
		t.Fatalf("AAAA = %v", vals)
	}
}
