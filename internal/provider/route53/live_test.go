//go:build live

package route53

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"

	"github.com/treestack/homeddns/internal/provider"
)

// TestLive runs against a real Route53 hosted zone. It only runs with the
// build tag "live" and ROUTE53_TEST_HOSTNAME set (mise run test:route53),
// uses the normal AWS credential chain and touches only that hostname,
// which must not have A or AAAA records yet.
func TestLive(t *testing.T) {
	name := os.Getenv("ROUTE53_TEST_HOSTNAME")
	if name == "" {
		t.Skip("ROUTE53_TEST_HOSTNAME is not set")
	}
	cfg, err := loadConfig(ctx, os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	client := newClient(route53.NewFromConfig(cfg), os.Getenv("ROUTE53_ZONE_ID"))
	zoneID, err := client.zoneFor(ctx, name)
	if err != nil {
		t.Fatal(err)
	}

	// liveSet returns the record set of the test hostname and type, or nil.
	liveSet := func(recordType string) *types.ResourceRecordSet {
		t.Helper()
		set, err := client.find(ctx, zoneID, name, recordType)
		if errors.Is(err, errNotFound) {
			return nil
		}
		if err != nil {
			t.Fatalf("reading the %s record: %v", recordType, err)
		}
		return set
	}
	for _, recordType := range []string{"A", "AAAA"} {
		if existing := liveSet(recordType); existing != nil {
			t.Fatalf("%s already has a %s record (%v); use an unused test hostname", name, recordType, values(existing))
		}
	}
	t.Cleanup(func() {
		for _, recordType := range []string{"A", "AAAA"} {
			set, err := client.find(ctx, zoneID, name, recordType)
			if errors.Is(err, errNotFound) {
				continue
			}
			if err == nil {
				err = client.change(ctx, zoneID, types.Change{Action: types.ChangeActionDelete, ResourceRecordSet: set})
			}
			if err != nil {
				t.Errorf("cleanup of %s %s failed: %v", recordType, name, err)
			}
		}
	})

	step := func(what string, record provider.Record, wantChanged bool) {
		t.Helper()
		changed, err := client.Upsert(ctx, "", record)
		if err != nil || changed != wantChanged {
			t.Fatalf("%s: changed=%v err=%v, want changed=%v", what, changed, err, wantChanged)
		}
		set := liveSet(record.Type)
		if set == nil || !slices.Equal(values(set), []string{record.Value}) || aws.ToInt64(set.TTL) != int64(record.TTL) {
			t.Fatalf("%s: record set is %+v", what, set)
		}
	}
	step("create A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, true)
	step("repeat A", provider.Record{Name: name, Type: "A", Value: "198.51.0.10", TTL: 60}, false)
	step("change A", provider.Record{Name: name, Type: "A", Value: "198.51.0.20", TTL: 60}, true)
	step("create AAAA", provider.Record{Name: name, Type: "AAAA", Value: "2a01:4f8::10", TTL: 60}, true)
	if set := liveSet("A"); set == nil || !slices.Equal(values(set), []string{"198.51.0.20"}) {
		t.Fatalf("A record after the AAAA update: %+v", set)
	}
}
