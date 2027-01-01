// Package status keeps the in-memory history of updates shown on the
// status page: per hostname the current addresses, the last result and
// when the hostname was last updated and last changed.
package status

import (
	"github.com/treestack/homeddns/internal/failure"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
)

// MaxEntries limits how many hostnames the store keeps.
const MaxEntries = 256

// Result words recorded by the store; they match the dyndns2 words.
const (
	Good     = "good"
	NoChange = "nochg"
	Failure  = "911"
)

// Entry is the state of one hostname.
type Entry struct {
	Hostname  string
	Addresses []netip.Addr
	Status    string
	// Seen is the time of the last update request; Changed the time of
	// the last good, zero if none was seen since the server started.
	Seen    time.Time
	Changed time.Time
	// LastFailure is the most recent 911, kept after later successes;
	// nil if none was recorded since the server started.
	LastFailure *FailureInfo
}

// Outcome is what happened to one record of a failed update.
type Outcome string

// Record outcomes of a failed update.
const (
	Changed      Outcome = "changed"
	Unchanged    Outcome = "unchanged"
	Failed       Outcome = "failed"
	NotAttempted Outcome = "not attempted"
)

// RecordOutcome is the result for one record of a failed update.
type RecordOutcome struct {
	Type   string // "A" or "AAAA"
	Addr   netip.Addr
	Result Outcome
}

// FailureInfo describes a recorded 911. Addr and Kind are set for an
// address rejected as not public (Kind from a fixed list); Records lists
// the records of a failure that reached the provider.
type FailureInfo struct {
	Time    time.Time
	Reason  failure.Reason
	Addr    netip.Addr
	Kind    string
	Records []RecordOutcome
}

func (f *FailureInfo) clone() *FailureInfo {
	if f == nil {
		return nil
	}
	c := *f
	c.Records = slices.Clone(f.Records)
	return &c
}

// Store is safe for concurrent use. The zero value is not usable; use New.
type Store struct {
	now     func() time.Time
	started time.Time

	mu      sync.Mutex
	entries map[string]Entry
}

// New returns an empty store. now defaults to time.Now.
func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, started: now(), entries: map[string]Entry{}}
}

// Started returns when the store was created.
func (s *Store) Started() time.Time { return s.started }

// Record stores a good or nochg result. It replaces the stored address
// of every family in addresses, keeps the address of every other family
// and keeps the last failure.
func (s *Store) Record(hostname, result string, addresses []netip.Addr) {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, known := s.entries[hostname]
	if !known && len(s.entries) >= MaxEntries {
		s.evictOldest()
	}
	entry.Hostname = hostname
	entry.Status = result
	entry.Seen = now
	entry.mergeAddresses(addresses)
	if result == Good {
		entry.Changed = now
	}
	s.entries[hostname] = entry
}

// RecordFailure stores a 911. It keeps the stored address of every
// family not in changed and stores those in changed (records updated
// before another one failed), which also sets the last change time; with
// nothing changed the last change time is kept. failure.Time is set to now.
func (s *Store) RecordFailure(hostname string, failure FailureInfo, changed []netip.Addr) {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, known := s.entries[hostname]
	if !known && len(s.entries) >= MaxEntries {
		s.evictOldest()
	}
	entry.Hostname = hostname
	entry.Status = Failure
	entry.Seen = now
	entry.mergeAddresses(changed)
	if len(changed) > 0 {
		entry.Changed = now
	}
	failure.Time = now
	entry.LastFailure = failure.clone()
	s.entries[hostname] = entry
}

// mergeAddresses stores every address in addrs in place of the stored
// address of its family and keeps the address of every other family, so
// that a router sending the two families in separate requests ends up
// with both. The result is sorted IPv4 first.
func (e *Entry) mergeAddresses(addrs []netip.Addr) {
	for _, addr := range addrs {
		e.Addresses = slices.DeleteFunc(e.Addresses, func(a netip.Addr) bool { return a.Is4() == addr.Is4() })
		e.Addresses = append(e.Addresses, addr)
	}
	slices.SortStableFunc(e.Addresses, ipv4First)
}

func (s *Store) evictOldest() {
	var oldest string
	var oldestSeen time.Time
	for name, entry := range s.entries {
		if oldest == "" || entry.Seen.Before(oldestSeen) {
			oldest, oldestSeen = name, entry.Seen
		}
	}
	delete(s.entries, oldest)
}

// Entries returns a copy of all entries sorted by hostname.
func (s *Store) Entries() []Entry {
	s.mu.Lock()
	entries := make([]Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		entry.Addresses = slices.Clone(entry.Addresses)
		entry.LastFailure = entry.LastFailure.clone()
		entries = append(entries, entry)
	}
	s.mu.Unlock()
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Hostname, b.Hostname) })
	return entries
}

// ipv4First orders IPv4 addresses before IPv6 addresses.
func ipv4First(a, b netip.Addr) int {
	switch {
	case a.Is4() == b.Is4():
		return 0
	case a.Is4():
		return -1
	default:
		return 1
	}
}
