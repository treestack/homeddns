// Package auth protects the update endpoints with HTTP Basic
// Authentication and limits failed logins per client address.
package auth

import (
	"net/netip"
	"sync"
	"time"
)

// Failed-login limit: after MaxFailures failures within Window, a client
// address is blocked until the window ends.
const (
	MaxFailures = 10
	Window      = 15 * time.Minute
	pruneAbove  = 1024
)

// Limiter counts failed logins per client address in fixed windows. It
// keeps its state in memory only.
type Limiter struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[netip.Addr]*failures
}

type failures struct {
	count int
	start time.Time
}

// NewLimiter returns a limiter using now as its clock.
func NewLimiter(now func() time.Time) *Limiter {
	return &Limiter{now: now, entries: map[netip.Addr]*failures{}}
}

// Blocked reports whether addr reached the failure limit in its current window.
func (l *Limiter) Blocked(addr netip.Addr) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[addr]
	if !ok {
		return false
	}
	if l.now().Sub(entry.start) >= Window {
		delete(l.entries, addr)
		return false
	}
	return entry.count >= MaxFailures
}

// Fail records a failed login from addr.
func (l *Limiter) Fail(addr netip.Addr) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.entries) > pruneAbove {
		for key, entry := range l.entries {
			if now.Sub(entry.start) >= Window {
				delete(l.entries, key)
			}
		}
	}
	entry, ok := l.entries[addr]
	if !ok || now.Sub(entry.start) >= Window {
		l.entries[addr] = &failures{count: 1, start: now}
		return
	}
	entry.count++
}

// Reset forgets the failures of addr after a successful login.
func (l *Limiter) Reset(addr netip.Addr) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, addr)
}

// size returns the number of tracked addresses (for tests).
func (l *Limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}
