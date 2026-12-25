package provider

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// ErrClosed is returned by a Reloadable after it was closed.
var ErrClosed = errors.New("provider is closed")

// releaseTimeout limits closing a replaced provider.
const releaseTimeout = 30 * time.Second

// Reloadable is a Provider whose underlying provider can be replaced while
// calls are running. Each call uses the provider that was current when it
// started. A replaced provider is closed once its last running call has
// finished, and every provider is closed exactly once.
type Reloadable struct {
	// BeforeClose, if set, runs once before Close releases the current
	// provider, for example to stop whatever replaces providers.
	BeforeClose func()

	mu      sync.Mutex
	current *holder
	closed  bool
	once    sync.Once
}

type holder struct {
	provider Provider
	calls    int  // running calls
	retired  bool // replaced or closed: close when calls reach 0
	released bool // Close was started
}

// NewReloadable returns a Reloadable that starts with p.
func NewReloadable(p Provider) *Reloadable {
	return &Reloadable{current: &holder{provider: p}}
}

// Swap makes p the current provider. The previous one is closed when its
// running calls have finished. After Close, p is closed at once and
// ErrClosed returned.
func (r *Reloadable) Swap(p Provider) error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		closeProvider(&holder{provider: p})
		return ErrClosed
	}
	old := r.current
	r.current = &holder{provider: p}
	release := r.retire(old)
	r.mu.Unlock()
	if release {
		closeProvider(old)
	}
	return nil
}

// retire marks h as no longer current and reports whether the caller must
// close it now. The caller holds r.mu.
func (r *Reloadable) retire(h *holder) bool {
	h.retired = true
	return r.shouldRelease(h)
}

func (r *Reloadable) shouldRelease(h *holder) bool {
	if h.retired && h.calls == 0 && !h.released {
		h.released = true
		return true
	}
	return false
}

func closeProvider(h *holder) {
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	if err := h.provider.Close(ctx); err != nil {
		slog.Warn("closing provider failed", "provider", h.provider.Name(), "error", err.Error())
	}
}

// acquire returns the current provider holder for one call.
func (r *Reloadable) acquire() (*holder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrClosed
	}
	r.current.calls++
	return r.current, nil
}

func (r *Reloadable) done(h *holder) {
	r.mu.Lock()
	h.calls--
	release := r.shouldRelease(h)
	r.mu.Unlock()
	if release {
		closeProvider(h)
	}
}

// Name returns the name of the current provider.
func (r *Reloadable) Name() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		return ""
	}
	return r.current.provider.Name()
}

// Get calls Get on the current provider.
func (r *Reloadable) Get(ctx context.Context, zone, name, recordType string) (Record, error) {
	h, err := r.acquire()
	if err != nil {
		return Record{}, err
	}
	defer r.done(h)
	return h.provider.Get(ctx, zone, name, recordType)
}

// Upsert calls Upsert on the current provider.
func (r *Reloadable) Upsert(ctx context.Context, zone string, record Record) (bool, error) {
	h, err := r.acquire()
	if err != nil {
		return false, err
	}
	defer r.done(h)
	return h.provider.Upsert(ctx, zone, record)
}

// Delete calls Delete on the current provider.
func (r *Reloadable) Delete(ctx context.Context, zone string, record Record) error {
	h, err := r.acquire()
	if err != nil {
		return err
	}
	defer r.done(h)
	return h.provider.Delete(ctx, zone, record)
}

// Close runs BeforeClose, then releases the current provider (once its
// running calls have finished). Further calls fail with ErrClosed. Only the
// first Close does anything.
func (r *Reloadable) Close(context.Context) error {
	r.once.Do(func() {
		if r.BeforeClose != nil {
			r.BeforeClose()
		}
		r.mu.Lock()
		r.closed = true
		old := r.current
		release := r.retire(old)
		r.mu.Unlock()
		if release {
			closeProvider(old)
		}
	})
	return nil
}
