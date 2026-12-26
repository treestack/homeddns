// Package auth protects the update endpoints with HTTP Basic
// Authentication and limits failed logins per client.
package auth

import (
	"net/netip"
	"sync"
	"time"
)

// Failed-login limit: after MaxFailures failures within Window, a client
// is blocked until the window ends.
const (
	MaxFailures = 10
	Window      = 15 * time.Minute
	// maxEntries caps the tracked clients; a new client then replaces the
	// one whose window started first.
	maxEntries = 4096
	// pruneInterval is the least time between two scans for expired entries.
	pruneInterval = time.Minute
)

// Limiter counts failed logins per client in fixed windows. An IPv4 client
// is its address, an IPv6 client its /64 network, since one host can use
// any address in it. State is kept in memory only.
type Limiter struct {
	mu        sync.Mutex
	now       func() time.Time
	entries   map[netip.Prefix]*failures
	lastPrune time.Time
}

type failures struct {
	count int
	start time.Time
}

// NewLimiter returns a limiter using now as its clock.
func NewLimiter(now func() time.Time) *Limiter {
	return &Limiter{now: now, entries: map[netip.Prefix]*failures{}, lastPrune: now()}
}

// limitKey returns the client an address is counted as. The zero address
// (unresolvable client) is its own bucket.
func limitKey(addr netip.Addr) netip.Prefix {
	addr = addr.Unmap()
	switch {
	case addr.Is4():
		return netip.PrefixFrom(addr, 32)
	case addr.Is6():
		return netip.PrefixFrom(addr.WithZone(""), 64).Masked()
	default:
		return netip.Prefix{}
	}
}

// Blocked reports whether addr's client reached the failure limit in its
// current window.
func (l *Limiter) Blocked(addr netip.Addr) bool {
	key := limitKey(addr)
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	if !ok {
		return false
	}
	if l.now().Sub(entry.start) >= Window {
		delete(l.entries, key)
		return false
	}
	return entry.count >= MaxFailures
}

// Fail records a failed login from addr.
func (l *Limiter) Fail(addr netip.Addr) {
	key := limitKey(addr)
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.lastPrune) >= pruneInterval {
		l.prune(now)
	}
	entry, ok := l.entries[key]
	if ok && now.Sub(entry.start) < Window {
		entry.count++
		return
	}
	if !ok && len(l.entries) >= maxEntries {
		l.evictOldest()
	}
	l.entries[key] = &failures{count: 1, start: now}
}

func (l *Limiter) prune(now time.Time) {
	l.lastPrune = now
	for key, entry := range l.entries {
		if now.Sub(entry.start) >= Window {
			delete(l.entries, key)
		}
	}
}

func (l *Limiter) evictOldest() {
	var oldest netip.Prefix
	var oldestStart time.Time
	first := true
	for key, entry := range l.entries {
		if first || entry.start.Before(oldestStart) {
			oldest, oldestStart, first = key, entry.start, false
		}
	}
	delete(l.entries, oldest)
}

// Reset forgets the failures of addr's client after a successful login.
func (l *Limiter) Reset(addr netip.Addr) {
	key := limitKey(addr)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// size returns the number of tracked clients (for tests).
func (l *Limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}
