package update

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
	"github.com/treestack/homeddns/internal/status"
)

func TestUpdatesOfOneHostnameDoNotOverlap(t *testing.T) {
	captureLogs(t)
	fake := providertest.NewFake()
	var active, maxActive atomic.Int32
	fake.Hook = func(context.Context, string, provider.Record) error {
		n := active.Add(1)
		for {
			m := maxActive.Load()
			if n <= m || maxActive.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		active.Add(-1)
		return nil
	}
	service := &Service{Provider: fake, TTL: 60}

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			// A router retrying while its first request still runs.
			service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: fmt.Sprintf("198.51.0.%d", 10+i)})
		})
	}
	wg.Wait()
	if got := maxActive.Load(); got != 1 {
		t.Fatalf("%d updates of one hostname reached the provider at the same time", got)
	}
	if service.locks.locks["home.example.com"] != nil {
		t.Error("lock entry not removed after the last update")
	}
}

func TestUpdatesOfDifferentHostnamesDoNotWait(t *testing.T) {
	captureLogs(t)
	fake := providertest.NewFake()
	stuck := make(chan struct{})
	entered := make(chan struct{})
	fake.Hook = func(_ context.Context, _ string, r provider.Record) error {
		if r.Name == "home.example.com" {
			close(entered)
			<-stuck
		}
		return nil
	}
	service := &Service{Provider: fake, TTL: 60}

	done := make(chan struct{})
	go func() {
		service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10"})
		close(done)
	}()
	<-entered
	result := service.Apply(context.Background(), Input{Hostname: "office.example.com", MyIP: "198.51.0.20"})
	close(stuck)
	<-done
	if result.Status != Good {
		t.Fatalf("office update = %s, want good", result.Status)
	}
}

func TestWaitingForHostnamePastTheLimit(t *testing.T) {
	captureLogs(t)
	fake := providertest.NewFake()
	stuck := make(chan struct{})
	entered := make(chan struct{})
	var calls atomic.Int32
	fake.Hook = func(context.Context, string, provider.Record) error {
		if calls.Add(1) == 1 {
			close(entered)
			<-stuck // ignores its context, like a hung API call
		}
		return nil
	}
	store := status.New(nil)
	service := &Service{Provider: fake, TTL: 60, Timeout: 50 * time.Millisecond, Status: store}

	done := make(chan struct{})
	go func() {
		service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.10"})
		close(done)
	}()
	<-entered
	start := time.Now()
	result := service.Apply(context.Background(), Input{Hostname: "home.example.com", MyIP: "198.51.0.20"})
	elapsed := time.Since(start)
	entries := store.Entries()
	close(stuck)
	<-done

	if result.Status != Failure {
		t.Fatalf("status = %s, want 911", result.Status)
	}
	if elapsed > time.Second {
		t.Errorf("waited %v, want the 50ms limit", elapsed)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("provider called %d times, want only the stuck call", n)
	}
	if len(entries) != 1 || entries[0].LastFailure.Reason != failure.Timeout {
		t.Fatalf("entries = %+v, want one failure with reason timeout", entries)
	}
	if r := entries[0].LastFailure.Records; len(r) != 1 || r[0].Result != status.NotAttempted {
		t.Errorf("records = %+v, want one not attempted", r)
	}
}
