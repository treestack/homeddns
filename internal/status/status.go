// Package status keeps the in-memory history of updates shown on the
// status page: per hostname the current addresses, the last result and
// when the hostname was last updated and last changed.
package status

import (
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

// Record stores the result of an update that reached the provider. For
// Failure the addresses are ignored and the stored ones kept.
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
	if result != Failure {
		entry.Addresses = slices.Clone(addresses)
	}
	if result == Good {
		entry.Changed = now
	}
	s.entries[hostname] = entry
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
		entries = append(entries, entry)
	}
	s.mu.Unlock()
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Hostname, b.Hostname) })
	return entries
}
