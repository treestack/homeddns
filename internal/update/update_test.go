package update

import (
	"bytes"
	"context"
	"errors"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
	"github.com/treestack/homeddns/internal/status"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	logging.Init(&buffer)
	t.Cleanup(func() { logging.Init(os.Stderr) })
	return &buffer
}

func record(name, recordType, value string) provider.Record {
	return provider.Record{Name: name, Type: recordType, Value: value, TTL: 60}
}

func TestSelectAddresses(t *testing.T) {
	client4 := netip.MustParseAddr("198.51.0.99")
	tests := []struct {
		name         string
		in           Input
		allowPrivate bool
		want         string
		wantErr      bool
	}{
		{"myip ipv4", Input{MyIP: "198.51.0.10"}, false, "198.51.0.10", false},
		{"myip ipv6", Input{MyIP: "2a01:4f8::10"}, false, "2a01:4f8::10", false},
		{"dual stack", Input{MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"}, false, "198.51.0.10,2a01:4f8::10", false},
		{"ipv6 in myip and ipv4 nowhere", Input{MyIP: "2a01:4f8::10", MyIPv6: ""}, false, "2a01:4f8::10", false},
		{"ipv4 in myipv6", Input{MyIPv6: "198.51.0.10"}, false, "", true},
		{"two ipv6", Input{MyIP: "2a01:4f8::10", MyIPv6: "2a01:4f8::20"}, false, "", true},
		{"bracketed", Input{MyIPv6: "[2a01:4f8::10]"}, false, "2a01:4f8::10", false},
		{"mapped", Input{MyIP: "::ffff:198.51.0.10"}, false, "198.51.0.10", false},
		{"zone id", Input{MyIPv6: "fe80::1%eth0"}, false, "", true},
		{"garbage", Input{MyIP: "garbage"}, false, "", true},
		{"automatic ipv4", Input{Client: client4}, false, "198.51.0.99", false},
		{"automatic ipv6", Input{Client: netip.MustParseAddr("2a01:4f8::10")}, false, "2a01:4f8::10", false},
		{"explicit wins over client", Input{MyIP: "198.51.0.10", Client: client4}, false, "198.51.0.10", false},
		{"client unresolvable", Input{ClientErr: errors.New("bad header")}, false, "", true},
		{"cgnat", Input{MyIP: "100.64.1.2"}, false, "", true},
		{"documentation", Input{MyIPv6: "2001:db8::1"}, false, "", true},
		{"private client", Input{Client: netip.MustParseAddr("10.0.0.2")}, false, "", true},
		{"private allowed", Input{MyIP: "192.168.1.10"}, true, "192.168.1.10", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := SelectAddresses(test.in, test.allowPrivate)
			if test.wantErr {
				if err == nil {
					t.Fatalf("got %v, want error", got)
				}
				return
			}
			if err != nil || (Result{Addresses: got}).AddressList() != test.want {
				t.Fatalf("got %v, %v; want %s", got, err, test.want)
			}
		})
	}
}

func TestApplyStatuses(t *testing.T) {
	tests := []struct {
		name      string
		in        Input
		existing  []provider.Record
		allow     string
		want      Status
		wantAddrs string
		wantCalls bool
	}{
		{"good", Input{Hostname: "home.example.com", MyIP: "198.51.0.10"}, nil, "", Good, "198.51.0.10", true},
		{"nochg", Input{Hostname: "home.example.com", MyIP: "198.51.0.10"},
			[]provider.Record{record("home.example.com", "A", "198.51.0.10")}, "", NoChange, "198.51.0.10", true},
		{"dual stack partly changed", Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"},
			[]provider.Record{record("home.example.com", "A", "198.51.0.10")}, "", Good, "198.51.0.10,2a01:4f8::10", true},
		{"normalised hostname", Input{Hostname: "Home.Example.COM.", MyIP: "198.51.0.10"}, nil, "", Good, "198.51.0.10", true},
		{"missing hostname", Input{MyIP: "198.51.0.10"}, nil, "", NotFQDN, "", false},
		{"single label", Input{Hostname: "home", MyIP: "198.51.0.10"}, nil, "", NotFQDN, "", false},
		{"public suffix", Input{Hostname: "co.uk", MyIP: "198.51.0.10"}, nil, "", NotFQDN, "", false},
		{"not allowed", Input{Hostname: "nas.example.com", MyIP: "198.51.0.10"}, nil, "home.example.com", NoHost, "", false},
		{"not allowed beats bad address", Input{Hostname: "nas.example.com", MyIP: "10.0.0.1"}, nil, "home.example.com", NoHost, "", false},
		{"bad address", Input{Hostname: "home.example.com", MyIP: "10.0.0.1"}, nil, "", Failure, "", false},
		{"two ipv6 no changes", Input{Hostname: "home.example.com", MyIP: "2a01:4f8::10", MyIPv6: "2a01:4f8::20"}, nil, "", Failure, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			captureLogs(t)
			fake := providertest.NewFake(test.existing...)
			service := &Service{Provider: fake, TTL: 60, Allowlist: hostname.ParseAllowlist(test.allow)}
			result := service.Apply(context.Background(), test.in)
			if result.Status != test.want || result.AddressList() != test.wantAddrs {
				t.Fatalf("result = %s %q, want %s %q", result.Status, result.AddressList(), test.want, test.wantAddrs)
			}
			if called := len(fake.Calls()) > 0; called != test.wantCalls {
				t.Fatalf("provider called = %v, want %v (calls %v)", called, test.wantCalls, fake.Calls())
			}
		})
	}
}

func TestApplySetsRecordsWithTTLAndZone(t *testing.T) {
	captureLogs(t)
	var zones []string
	fake := providertest.NewFake()
	fake.Hook = func(_ context.Context, op string, r provider.Record) error {
		zones = append(zones, op+":"+r.Name+":"+r.Type)
		return nil
	}
	service := &Service{Provider: fake, TTL: 300, Domain: "dyn.example.com"}
	result := service.Apply(context.Background(), Input{Hostname: "home.dyn.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"})
	if result.Status != Good {
		t.Fatalf("status = %s", result.Status)
	}
	a, _ := fake.Record("home.dyn.example.com", "A")
	aaaa, _ := fake.Record("home.dyn.example.com", "AAAA")
	if a.Value != "198.51.0.10" || aaaa.Value != "2a01:4f8::10" || a.TTL != 300 {
		t.Fatalf("records = %+v %+v", a, aaaa)
	}
	if strings.Join(fake.Calls(), ";") != "upsert A home.dyn.example.com 198.51.0.10;upsert AAAA home.dyn.example.com 2a01:4f8::10" {
		t.Fatalf("calls = %v", fake.Calls())
	}
}

func TestApplyZoneHint(t *testing.T) {
	captureLogs(t)
	zp := &zoneProvider{Fake: providertest.NewFake()}
	service := &Service{Provider: zp, TTL: 60, Domain: "dyn.example.com"}
	service.Apply(context.Background(), Input{Hostname: "home.dyn.example.com", MyIP: "198.51.0.10"})
	service.Apply(context.Background(), Input{Hostname: "home.example.co.uk", MyIP: "198.51.0.10"})
	if strings.Join(zp.zones, ",") != "dyn.example.com,example.co.uk" {
		t.Fatalf("zones = %v", zp.zones)
	}
}

type zoneProvider struct {
	*providertest.Fake
	zones []string
}

func (z *zoneProvider) Upsert(ctx context.Context, zone string, r provider.Record) (bool, error) {
	z.zones = append(z.zones, zone)
	return z.Fake.Upsert(ctx, zone, r)
}

func TestApplyProviderError(t *testing.T) {
	logs := captureLogs(t)
	fake := providertest.NewFake()
	fake.Hook = func(context.Context, string, provider.Record) error { return errors.New("api down") }
	result := (&Service{Provider: fake}).Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10"})
	if result.Status != Failure || result.AddressList() != "198.51.0.10" {
		t.Fatalf("result = %+v", result)
	}
	if !strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("provider error not logged at error level:\n%s", logs)
	}
}

func TestApplyPartialFailure(t *testing.T) {
	logs := captureLogs(t)
	fake := providertest.NewFake()
	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Type == "AAAA" {
			return errors.New("aaaa rejected")
		}
		return nil
	}
	result := (&Service{Provider: fake}).Apply(context.Background(),
		Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"})
	if result.Status != Failure || result.AddressList() != "198.51.0.10,2a01:4f8::10" {
		t.Fatalf("result = %s %s", result.Status, result.AddressList())
	}
	if a, ok := fake.Record("home.example.com", "A"); !ok || a.Value != "198.51.0.10" {
		t.Fatal("changed A record was rolled back")
	}
	out := logs.String()
	if !strings.Contains(out, "partial update") || !strings.Contains(out, `changed="A 198.51.0.10"`) || !strings.Contains(out, "type=AAAA") {
		t.Errorf("partial failure not logged with changed and failed record:\n%s", out)
	}
}

func TestApplyTimeout(t *testing.T) {
	captureLogs(t)
	fake := providertest.NewFake()
	fake.Hook = func(ctx context.Context, _ string, _ provider.Record) error {
		<-ctx.Done()
		return ctx.Err()
	}
	start := time.Now()
	result := (&Service{Provider: fake, Timeout: 50 * time.Millisecond}).Apply(context.Background(),
		Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::10"})
	if result.Status != Failure {
		t.Fatalf("status = %s, want 911", result.Status)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("timeout not shared across calls: %v", elapsed)
	}
}

func TestApplyLogsOutcome(t *testing.T) {
	logs := captureLogs(t)
	(&Service{Provider: providertest.NewFake()}).Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10"})
	if out := logs.String(); !strings.Contains(out, "level=INFO") || !strings.Contains(out, "hostname=home.example.com") || !strings.Contains(out, "198.51.0.10") {
		t.Errorf("successful update not logged:\n%s", out)
	}
}

func TestCleanup(t *testing.T) {
	const name = "home.example.com"
	tests := []struct {
		name       string
		enabled    bool
		in         Input
		existing   []provider.Record
		failOn     string
		wantA      bool // A record still present afterwards
		wantStatus Status
	}{
		{"disabled", false, Input{MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "", true, Good},
		{"switch to ipv6", true, Input{MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "", false, Good},
		{"nochg also cleans", true, Input{MyIPv6: "2a01:4f8::10"},
			[]provider.Record{record(name, "A", "198.51.0.10"), record(name, "AAAA", "2a01:4f8::10")}, "", false, NoChange},
		{"no stale record", true, Input{MyIPv6: "2a01:4f8::10"}, nil, "", false, Good},
		{"dual stack", true, Input{MyIP: "198.51.0.20", MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "", true, Good},
		{"update failed", true, Input{MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "upsert", true, Failure},
		{"delete fails", true, Input{MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "delete", true, Good},
		{"get fails", true, Input{MyIPv6: "2a01:4f8::10"}, []provider.Record{record(name, "A", "198.51.0.10")}, "get", true, Good},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			logs := captureLogs(t)
			fake := providertest.NewFake(test.existing...)
			fake.Hook = func(_ context.Context, op string, _ provider.Record) error {
				if op == test.failOn {
					return errors.New(op + " failed")
				}
				return nil
			}
			in := test.in
			in.Hostname = name
			result := (&Service{Provider: fake, CleanupStaleRecord: test.enabled}).Apply(context.Background(), in)
			if result.Status != test.wantStatus {
				t.Fatalf("status = %s, want %s", result.Status, test.wantStatus)
			}
			if _, ok := fake.Record(name, "A"); ok != test.wantA {
				t.Fatalf("A record present = %v, want %v (calls %v)", ok, test.wantA, fake.Calls())
			}
			if (test.failOn == "delete" || test.failOn == "get") && !strings.Contains(logs.String(), "level=WARN") {
				t.Errorf("cleanup failure not logged as warning:\n%s", logs)
			}
			if test.name == "switch to ipv6" && !strings.Contains(logs.String(), "deleted stale record") {
				t.Errorf("deletion not logged:\n%s", logs)
			}
		})
	}
}

func TestCleanupConcurrentChange(t *testing.T) {
	captureLogs(t)
	const name = "home.example.com"
	fake := providertest.NewFake(record(name, "A", "198.51.0.10"))
	fake.Hook = func(ctx context.Context, op string, _ provider.Record) error {
		if op == "delete" {
			// Someone else changes the A record between read and delete.
			fake.Hook = nil
			fake.Upsert(ctx, "example.com", record(name, "A", "198.51.0.20"))
		}
		return nil
	}
	result := (&Service{Provider: fake, CleanupStaleRecord: true}).Apply(context.Background(), Input{Hostname: name, MyIPv6: "2a01:4f8::10"})
	if result.Status != Good {
		t.Fatalf("status = %s", result.Status)
	}
	if a, ok := fake.Record(name, "A"); !ok || a.Value != "198.51.0.20" {
		t.Fatalf("concurrently changed record was deleted: %+v %v", a, ok)
	}
}

func TestApplyRecordsStatus(t *testing.T) {
	captureLogs(t)
	fake := providertest.NewFake()
	store := status.New(nil)
	service := &Service{Provider: fake, TTL: 60, Allowlist: hostname.ParseAllowlist("home.example.com"), Status: store}
	ctx := context.Background()

	// nohost and notfqdn: not recorded.
	service.Apply(ctx, Input{Hostname: "other.example.com", MyIP: "198.51.0.10"})
	service.Apply(ctx, Input{Hostname: "not a host", MyIP: "198.51.0.10"})
	if entries := store.Entries(); len(entries) != 0 {
		t.Fatalf("rejected requests recorded: %+v", entries)
	}

	service.Apply(ctx, Input{Hostname: "HOME.example.com", MyIP: "198.51.0.10"})
	entries := store.Entries()
	if len(entries) != 1 || entries[0].Hostname != "home.example.com" || entries[0].Status != "good" ||
		len(entries[0].Addresses) != 1 || entries[0].Addresses[0].String() != "198.51.0.10" {
		t.Fatalf("good not recorded: %+v", entries)
	}

	fake.Hook = func(context.Context, string, provider.Record) error { return errors.New("api down") }
	service.Apply(ctx, Input{Hostname: "home.example.com", MyIP: "198.51.0.11"})
	entries = store.Entries()
	if entries[0].Status != "911" || entries[0].Addresses[0].String() != "198.51.0.10" {
		t.Fatalf("failure not recorded as expected: %+v", entries)
	}
}

func dualStackService(t *testing.T) (*Service, *providertest.Fake, *status.Store) {
	t.Helper()
	captureLogs(t)
	fake := providertest.NewFake()
	store := status.New(nil)
	service := &Service{Provider: fake, TTL: 60, Allowlist: hostname.ParseAllowlist("home.example.com"), Status: store}
	if r := service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::1"}); r.Status != Good {
		t.Fatalf("seed update = %s", r.Status)
	}
	return service, fake, store
}

func onlyEntry(t *testing.T, store *status.Store) status.Entry {
	t.Helper()
	entries := store.Entries()
	if len(entries) != 1 {
		t.Fatalf("%d entries", len(entries))
	}
	return entries[0]
}

func TestApplyRecordsAddressRejections(t *testing.T) {
	tests := []struct {
		name   string
		in     Input
		reason failure.Reason
	}{
		{"not public", Input{MyIP: "100.64.1.2"}, failure.AddressNotPublic},
		{"invalid", Input{MyIP: "not-an-ip"}, failure.AddressInvalid},
		{"IPv4 in myipv6", Input{MyIPv6: "198.51.0.20"}, failure.AddressInvalid},
		{"two of a family", Input{MyIP: "198.51.0.20", MyIPv6: "198.51.0.21"}, failure.AddressInvalid},
		{"client unknown", Input{ClientErr: errors.New("bad X-Forwarded-For")}, failure.ClientAddressUnknown},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, fake, store := dualStackService(t)
			calls := len(fake.Calls())
			in := test.in
			in.Hostname = "home.example.com"
			result := service.Apply(context.Background(), in)
			if result.Status != Failure || len(result.Addresses) != 0 {
				t.Fatalf("router result = %s %q, want plain 911", result.Status, result.AddressList())
			}
			if len(fake.Calls()) != calls {
				t.Fatal("provider contacted")
			}
			e := onlyEntry(t, store)
			if e.Status != "911" || len(e.Addresses) != 2 || e.Addresses[0].String() != "198.51.0.10" {
				t.Errorf("entry = %+v", e)
			}
			if e.LastFailure == nil || e.LastFailure.Reason != test.reason || len(e.LastFailure.Records) != 0 {
				t.Fatalf("last failure = %+v", e.LastFailure)
			}
		})
	}
}

func TestApplyNonPublicCarriesAddressAndKind(t *testing.T) {
	service, _, store := dualStackService(t)
	service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "100.64.1.2"})
	f := onlyEntry(t, store).LastFailure
	if f.Addr.String() != "100.64.1.2" || !strings.Contains(f.Kind, "carrier-grade NAT") {
		t.Errorf("failure = %+v", f)
	}
}

func TestApplyRecordsPartialFailure(t *testing.T) {
	service, fake, store := dualStackService(t)
	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Type == "AAAA" {
			return provider.Failure(failure.RateLimited, errors.New("netcup says 4013 for customer 12345"))
		}
		return nil
	}
	result := service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.20", MyIPv6: "2a01:4f8::2"})
	if result.Status != Failure || result.AddressList() != "198.51.0.20,2a01:4f8::2" {
		t.Fatalf("router result = %s %s", result.Status, result.AddressList())
	}
	e := onlyEntry(t, store)
	if got := []string{e.Addresses[0].String(), e.Addresses[1].String()}; got[0] != "198.51.0.20" || got[1] != "2a01:4f8::1" {
		t.Errorf("addresses = %v, want changed A and old AAAA", got)
	}
	f := e.LastFailure
	want := []status.RecordOutcome{
		{Type: "A", Addr: netip.MustParseAddr("198.51.0.20"), Result: status.Changed},
		{Type: "AAAA", Addr: netip.MustParseAddr("2a01:4f8::2"), Result: status.Failed},
	}
	if f == nil || f.Reason != failure.RateLimited || len(f.Records) != 2 || f.Records[0] != want[0] || f.Records[1] != want[1] {
		t.Fatalf("last failure = %+v", f)
	}
}

func TestApplyRecordsUnchangedAndNotAttempted(t *testing.T) {
	service, fake, store := dualStackService(t)
	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Type == "AAAA" {
			return errors.New("aaaa rejected")
		}
		return nil
	}
	service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10", MyIPv6: "2a01:4f8::2"})
	f := onlyEntry(t, store).LastFailure
	if f.Reason != failure.ProviderError || f.Records[0].Result != status.Unchanged || f.Records[1].Result != status.Failed {
		t.Errorf("unchanged A, failed AAAA: %+v", f)
	}

	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Type == "A" {
			return errors.New("a rejected")
		}
		return nil
	}
	service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.30", MyIPv6: "2a01:4f8::3"})
	f = onlyEntry(t, store).LastFailure
	if f.Records[0].Result != status.Failed || f.Records[1].Result != status.NotAttempted {
		t.Errorf("failed A, AAAA not attempted: %+v", f)
	}
}

func TestApplyRecordsTimeoutReason(t *testing.T) {
	service, fake, store := dualStackService(t)
	service.Timeout = 50 * time.Millisecond
	fake.Hook = func(ctx context.Context, _ string, _ provider.Record) error {
		<-ctx.Done()
		return ctx.Err()
	}
	service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.40"})
	if f := onlyEntry(t, store).LastFailure; f.Reason != failure.Timeout {
		t.Errorf("reason = %q, want timeout", f.Reason)
	}
}
