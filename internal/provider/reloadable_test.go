package provider

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// stub is a Provider that counts closes and can block Get calls.
type stub struct {
	name    string
	closed  atomic.Int32
	started chan struct{} // receives one value per started Get, if set
	release chan struct{} // Get blocks until it is closed, if set
}

func (s *stub) Name() string { return s.name }
func (s *stub) Get(ctx context.Context, zone, name, recordType string) (Record, error) {
	if s.started != nil {
		s.started <- struct{}{}
	}
	if s.release != nil {
		<-s.release
	}
	return Record{Name: s.name}, nil
}
func (s *stub) Upsert(context.Context, string, Record) (bool, error) { return true, nil }
func (s *stub) Delete(context.Context, string, Record) error         { return nil }
func (s *stub) Close(context.Context) error                          { s.closed.Add(1); return nil }

func TestReloadableUsesCurrentProvider(t *testing.T) {
	a, b := &stub{name: "a"}, &stub{name: "b"}
	r := NewReloadable(a)
	if rec, _ := r.Get(context.Background(), "z", "n", "A"); rec.Name != "a" {
		t.Fatalf("got %q, want a", rec.Name)
	}
	if err := r.Swap(b); err != nil {
		t.Fatal(err)
	}
	if rec, _ := r.Get(context.Background(), "z", "n", "A"); rec.Name != "b" {
		t.Errorf("got %q, want b", rec.Name)
	}
	if a.closed.Load() != 1 || b.closed.Load() != 0 {
		t.Errorf("closed: a=%d b=%d, want 1 and 0", a.closed.Load(), b.closed.Load())
	}
}

func TestReloadableReleasesAfterRunningCalls(t *testing.T) {
	old := &stub{name: "old", started: make(chan struct{}, 1), release: make(chan struct{})}
	r := NewReloadable(old)

	done := make(chan Record)
	go func() {
		rec, _ := r.Get(context.Background(), "z", "n", "A")
		done <- rec
	}()
	<-old.started // the call is running at the old provider

	replacement := &stub{name: "new"}
	if err := r.Swap(replacement); err != nil {
		t.Fatal(err)
	}
	if old.closed.Load() != 0 {
		t.Fatal("old provider closed while a call is running")
	}
	if rec, _ := r.Get(context.Background(), "z", "n", "A"); rec.Name != "new" {
		t.Errorf("new call used %q", rec.Name)
	}

	close(old.release)
	if rec := <-done; rec.Name != "old" {
		t.Errorf("running call finished at %q, want old", rec.Name)
	}
	waitFor(t, func() bool { return old.closed.Load() == 1 })
}

func TestReloadableCloseReleasesOnceAndStopsCalls(t *testing.T) {
	a := &stub{name: "a"}
	r := NewReloadable(a)
	var before atomic.Int32
	r.BeforeClose = func() { before.Add(1) }

	_ = r.Close(context.Background())
	_ = r.Close(context.Background())
	if a.closed.Load() != 1 || before.Load() != 1 {
		t.Errorf("closed %d times, BeforeClose ran %d times; want 1 and 1", a.closed.Load(), before.Load())
	}
	if _, err := r.Get(context.Background(), "z", "n", "A"); err != ErrClosed {
		t.Errorf("Get after Close: %v, want ErrClosed", err)
	}
}

func TestReloadableSwapAfterCloseClosesNewProvider(t *testing.T) {
	r := NewReloadable(&stub{name: "a"})
	_ = r.Close(context.Background())
	late := &stub{name: "late"}
	if err := r.Swap(late); err != ErrClosed {
		t.Errorf("Swap after Close: %v, want ErrClosed", err)
	}
	if late.closed.Load() != 1 {
		t.Errorf("late provider closed %d times, want 1", late.closed.Load())
	}
}

func TestReloadableCloseWaitsForRunningCall(t *testing.T) {
	a := &stub{name: "a", started: make(chan struct{}, 1), release: make(chan struct{})}
	r := NewReloadable(a)
	finished := make(chan struct{})
	go func() { _, _ = r.Get(context.Background(), "z", "n", "A"); close(finished) }()
	<-a.started

	_ = r.Close(context.Background())
	if a.closed.Load() != 0 {
		t.Fatal("provider closed while a call is running")
	}
	close(a.release)
	<-finished
	waitFor(t, func() bool { return a.closed.Load() == 1 })
}

func TestReloadableConcurrentSwaps(t *testing.T) {
	first := &stub{name: "0"}
	r := NewReloadable(first)
	all := []*stub{first}
	var allMu sync.Mutex

	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_, _ = r.Get(context.Background(), "z", "n", "A")
					_, _ = r.Upsert(context.Background(), "z", Record{})
				}
			}
		}()
	}
	for i := 1; i <= 50; i++ {
		next := &stub{name: "p"}
		allMu.Lock()
		all = append(all, next)
		allMu.Unlock()
		if err := r.Swap(next); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	wg.Wait()
	_ = r.Close(context.Background())

	allMu.Lock()
	defer allMu.Unlock()
	for i, p := range all {
		i, p := i, p
		waitFor(t, func() bool { return p.closed.Load() == 1 })
		if p.closed.Load() != 1 {
			t.Errorf("provider %d closed %d times, want 1", i, p.closed.Load())
		}
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
