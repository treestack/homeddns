package update

import (
	"context"
	"sync"
)

// hostLocks serialises updates per hostname, so that two updates of one
// hostname never read and write the same records at the same time. The
// zero value is ready to use.
type hostLocks struct {
	mu    sync.Mutex
	locks map[string]*hostLock
}

// hostLock is a one-slot channel instead of a mutex, so waiting for it
// stops when the update's context ends. users counts the updates holding
// or waiting for it; the entry is removed when it drops to zero.
type hostLock struct {
	slot  chan struct{}
	users int
}

// acquire takes the lock for name, or returns the context's error if it
// ends first. Release with the returned function.
func (h *hostLocks) acquire(ctx context.Context, name string) (release func(), err error) {
	h.mu.Lock()
	if h.locks == nil {
		h.locks = make(map[string]*hostLock)
	}
	lock := h.locks[name]
	if lock == nil {
		lock = &hostLock{slot: make(chan struct{}, 1)}
		h.locks[name] = lock
	}
	lock.users++
	h.mu.Unlock()

	select {
	case lock.slot <- struct{}{}:
		return func() {
			<-lock.slot
			h.leave(name, lock)
		}, nil
	case <-ctx.Done():
		h.leave(name, lock)
		return nil, ctx.Err()
	}
}

func (h *hostLocks) leave(name string, lock *hostLock) {
	h.mu.Lock()
	defer h.mu.Unlock()
	lock.users--
	if lock.users == 0 {
		delete(h.locks, name)
	}
}
