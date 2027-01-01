package status

import (
	"fmt"
	"net/netip"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/failure"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }
func (c *clock) advance(d time.Duration) {
	c.t = c.t.Add(d)
}

func newStore() (*Store, *clock) {
	c := &clock{t: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)}
	return New(c.now), c
}

var (
	addr1 = netip.MustParseAddr("198.51.0.10")
	addr2 = netip.MustParseAddr("198.51.0.11")
)

func only(t *testing.T, s *Store) Entry {
	t.Helper()
	entries := s.Entries()
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	return entries[0]
}

func TestGoodSetsBothTimes(t *testing.T) {
	s, c := newStore()
	s.Record("home.example.com", Good, []netip.Addr{addr1})
	e := only(t, s)
	if e.Status != Good || e.Addresses[0] != addr1 || !e.Seen.Equal(c.t) || !e.Changed.Equal(c.t) {
		t.Fatalf("unexpected entry %+v", e)
	}
}

func TestNoChangeKeepsChangeTime(t *testing.T) {
	s, c := newStore()
	s.Record("home.example.com", Good, []netip.Addr{addr1})
	changed := c.t
	c.advance(5 * time.Minute)
	s.Record("home.example.com", NoChange, []netip.Addr{addr1})
	e := only(t, s)
	if e.Status != NoChange || !e.Seen.Equal(c.t) || !e.Changed.Equal(changed) {
		t.Fatalf("unexpected entry %+v", e)
	}
}

func TestNoChangeForNewHostnameHasNoChangeTime(t *testing.T) {
	s, _ := newStore()
	s.Record("home.example.com", NoChange, []netip.Addr{addr1})
	if e := only(t, s); !e.Changed.IsZero() {
		t.Fatalf("Changed = %v, want zero", e.Changed)
	}
}

func TestFailureKeepsAddresses(t *testing.T) {
	s, c := newStore()
	s.Record("home.example.com", Good, []netip.Addr{addr1})
	changed := c.t
	c.advance(time.Minute)
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.ProviderError, Records: []RecordOutcome{{"A", addr2, Failed}}}, nil)
	e := only(t, s)
	if e.Status != Failure || e.Addresses[0] != addr1 || !e.Seen.Equal(c.t) || !e.Changed.Equal(changed) {
		t.Fatalf("unexpected entry %+v", e)
	}
}

func TestEvictsOldest(t *testing.T) {
	s, c := newStore()
	for i := range MaxEntries {
		s.Record(fmt.Sprintf("h%03d.example.com", i), Good, []netip.Addr{addr1})
		c.advance(time.Second)
	}
	// h000 is refreshed, so h001 becomes the oldest.
	s.Record("h000.example.com", NoChange, []netip.Addr{addr1})
	c.advance(time.Second)
	s.Record("new.example.com", Good, []netip.Addr{addr1})

	entries := s.Entries()
	if len(entries) != MaxEntries {
		t.Fatalf("got %d entries, want %d", len(entries), MaxEntries)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Hostname] = true
	}
	if names["h001.example.com"] || !names["h000.example.com"] || !names["new.example.com"] {
		t.Fatal("wrong entry evicted")
	}
}

func TestEntriesSortedAndCopied(t *testing.T) {
	s, _ := newStore()
	s.Record("b.example.com", Good, []netip.Addr{addr1})
	s.Record("a.example.com", Good, []netip.Addr{addr1})
	entries := s.Entries()
	if entries[0].Hostname != "a.example.com" || entries[1].Hostname != "b.example.com" {
		t.Fatalf("not sorted: %v, %v", entries[0].Hostname, entries[1].Hostname)
	}
	entries[0].Addresses[0] = addr2
	if s.Entries()[0].Addresses[0] != addr1 {
		t.Fatal("Entries exposes internal state")
	}
}

var (
	v4old = netip.MustParseAddr("198.51.0.10")
	v4new = netip.MustParseAddr("198.51.0.20")
	v6old = netip.MustParseAddr("2a01:4f8::1")
	v6new = netip.MustParseAddr("2a01:4f8::2")
)

func TestRecordFailureKeepsUnchangedAndStoresChanged(t *testing.T) {
	s, c := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v4old, v6old})
	changedAt := c.t
	c.advance(time.Minute)
	outcomes := []RecordOutcome{{"A", v4new, Changed}, {"AAAA", v6new, Failed}}
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.Timeout, Records: outcomes}, []netip.Addr{v4new})

	e := only(t, s)
	if e.Status != Failure || !e.Seen.Equal(c.t) || !e.Changed.Equal(c.t) || e.Changed.Equal(changedAt) {
		t.Errorf("status %q, seen %v, changed %v; want the change time of the partial failure", e.Status, e.Seen, e.Changed)
	}
	if len(e.Addresses) != 2 || e.Addresses[0] != v4new || e.Addresses[1] != v6old {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4new, v6old)
	}
	f := e.LastFailure
	if f == nil || f.Reason != failure.Timeout || !f.Time.Equal(c.t) || len(f.Records) != 2 || f.Records[1].Result != Failed {
		t.Fatalf("last failure = %+v", f)
	}
}

func TestRecordFailureForNewHostname(t *testing.T) {
	s, _ := newStore()
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.AddressNotPublic, Addr: netip.MustParseAddr("100.64.1.2"), Kind: "carrier-grade NAT address (RFC 6598)"}, nil)
	e := only(t, s)
	if e.Status != Failure || len(e.Addresses) != 0 || !e.Changed.IsZero() {
		t.Errorf("entry = %+v", e)
	}
	if e.LastFailure == nil || e.LastFailure.Reason != failure.AddressNotPublic || e.LastFailure.Kind == "" {
		t.Errorf("last failure = %+v", e.LastFailure)
	}
}

func TestLastFailureSurvivesSuccess(t *testing.T) {
	s, c := newStore()
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.RateLimited}, nil)
	failedAt := c.t
	c.advance(5 * time.Minute)
	s.Record("home.example.com", Good, []netip.Addr{v4old})
	e := only(t, s)
	if e.Status != Good || e.LastFailure == nil || e.LastFailure.Reason != failure.RateLimited || !e.LastFailure.Time.Equal(failedAt) {
		t.Errorf("entry = %+v, last failure = %+v", e, e.LastFailure)
	}
}

func TestLastFailureCopied(t *testing.T) {
	s, _ := newStore()
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.Timeout, Records: []RecordOutcome{{"A", v4new, Failed}}}, nil)
	e := only(t, s)
	e.LastFailure.Records[0].Result = Changed
	e.LastFailure.Reason = failure.ProviderError
	if again := only(t, s); again.LastFailure.Reason != failure.Timeout || again.LastFailure.Records[0].Result != Failed {
		t.Error("Entries returned shared failure data")
	}
}

func TestFailuresRespectBound(t *testing.T) {
	s, c := newStore()
	for i := 0; i < MaxEntries+10; i++ {
		c.advance(time.Second)
		s.RecordFailure(fmt.Sprintf("h%03d.example.com", i), FailureInfo{Reason: failure.AddressInvalid}, nil)
	}
	if got := len(s.Entries()); got != MaxEntries {
		t.Errorf("%d entries, want %d", got, MaxEntries)
	}
}

func TestRecordKeepsOtherFamily(t *testing.T) {
	s, c := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v6old})
	c.advance(5 * time.Minute)
	s.Record("home.example.com", Good, []netip.Addr{v4old})

	e := only(t, s)
	if len(e.Addresses) != 2 || e.Addresses[0] != v4old || e.Addresses[1] != v6old {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4old, v6old)
	}
	if !e.Seen.Equal(c.t) {
		t.Errorf("seen = %v, want %v", e.Seen, c.t)
	}
}

func TestRecordReplacesOnlyItsOwnFamily(t *testing.T) {
	s, _ := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v4old, v6old})
	s.Record("home.example.com", Good, []netip.Addr{v4new})

	e := only(t, s)
	if len(e.Addresses) != 2 || e.Addresses[0] != v4new || e.Addresses[1] != v6old {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4new, v6old)
	}
}

func TestNoChangeKeepsOtherFamily(t *testing.T) {
	s, _ := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v4old, v6old})
	s.Record("home.example.com", NoChange, []netip.Addr{v6old})

	e := only(t, s)
	if len(e.Addresses) != 2 || e.Addresses[0] != v4old || e.Addresses[1] != v6old {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4old, v6old)
	}
}

func TestRecordDualStackReplacesBothFamilies(t *testing.T) {
	s, _ := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v4old, v6old})
	s.Record("home.example.com", Good, []netip.Addr{v4new, v6new})

	e := only(t, s)
	if len(e.Addresses) != 2 || e.Addresses[0] != v4new || e.Addresses[1] != v6new {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4new, v6new)
	}
}

func TestRecordAfterFailureKeepsOtherFamily(t *testing.T) {
	s, _ := newStore()
	s.Record("home.example.com", Good, []netip.Addr{v4old, v6old})
	s.RecordFailure("home.example.com", FailureInfo{Reason: failure.Timeout}, nil)
	s.Record("home.example.com", Good, []netip.Addr{v6new})

	e := only(t, s)
	if len(e.Addresses) != 2 || e.Addresses[0] != v4old || e.Addresses[1] != v6new {
		t.Errorf("addresses = %v, want [%v %v]", e.Addresses, v4old, v6new)
	}
}
