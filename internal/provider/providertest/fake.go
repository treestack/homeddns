// Package providertest offers an in-memory provider and a contract test
// that every provider implementation should pass. It is meant for tests
// only.
package providertest

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/treestack/homeddns/internal/provider"
)

// Fake is an in-memory provider. Hook, if set, runs before every operation
// and can fail it or block until the context ends.
type Fake struct {
	mu      sync.Mutex
	records map[string]provider.Record
	calls   []string
	closed  bool

	Hook func(ctx context.Context, op string, record provider.Record) error
}

// NewFake returns a Fake holding the given records.
func NewFake(records ...provider.Record) *Fake {
	fake := &Fake{records: map[string]provider.Record{}}
	for _, record := range records {
		fake.records[key(record.Name, record.Type)] = record
	}
	return fake
}

func key(name, recordType string) string {
	return strings.ToLower(name) + " " + strings.ToUpper(recordType)
}

func (f *Fake) before(ctx context.Context, op string, record provider.Record) error {
	f.mu.Lock()
	f.calls = append(f.calls, strings.TrimSpace(fmt.Sprintf("%s %s %s %s", op, record.Type, record.Name, record.Value)))
	hook := f.hook()
	f.mu.Unlock()
	if hook != nil {
		return hook(ctx, op, record)
	}
	return nil
}

func (f *Fake) hook() func(context.Context, string, provider.Record) error { return f.Hook }

// Name implements provider.Provider.
func (f *Fake) Name() string { return "fake" }

// Get implements provider.Provider.
func (f *Fake) Get(ctx context.Context, _ string, name, recordType string) (provider.Record, error) {
	if err := f.before(ctx, "get", provider.Record{Name: name, Type: recordType}); err != nil {
		return provider.Record{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	record, ok := f.records[key(name, recordType)]
	if !ok {
		return provider.Record{}, provider.ErrNotFound
	}
	return record, nil
}

// Upsert implements provider.Provider.
func (f *Fake) Upsert(ctx context.Context, _ string, record provider.Record) (bool, error) {
	if err := f.before(ctx, "upsert", record); err != nil {
		return false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if existing, ok := f.records[key(record.Name, record.Type)]; ok && existing.Value == record.Value {
		return false, nil
	}
	f.records[key(record.Name, record.Type)] = record
	return true, nil
}

// Delete implements provider.Provider.
func (f *Fake) Delete(ctx context.Context, _ string, record provider.Record) error {
	if err := f.before(ctx, "delete", record); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	existing, ok := f.records[key(record.Name, record.Type)]
	if !ok || existing.Value != record.Value {
		return provider.ErrNotFound
	}
	delete(f.records, key(record.Name, record.Type))
	return nil
}

// Close implements provider.Provider.
func (f *Fake) Close(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

// Record returns the stored record and whether it exists.
func (f *Fake) Record(name, recordType string) (provider.Record, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	record, ok := f.records[key(name, recordType)]
	return record, ok
}

// Calls returns the operations performed so far, e.g. "upsert A home.example.com 198.51.0.10".
func (f *Fake) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

// Closed reports whether Close was called.
func (f *Fake) Closed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}
