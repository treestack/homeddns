package status

import (
	"fmt"
	"net/netip"
	"testing"
	"time"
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
	s.Record("home.example.com", Failure, []netip.Addr{addr2})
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
