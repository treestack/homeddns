// Package secretreload applies changed secret files to the running server:
// it polls the files named by <NAME>_FILE settings and, when new contents
// have settled, replaces the provider and the Basic Auth credentials.
package secretreload

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/provider"
)

// createTimeout limits creating a provider from new values.
const createTimeout = 30 * time.Second

// Watcher checks secret files and applies their changes.
type Watcher struct {
	// Files maps each watched secret setting to its file path.
	Files map[string]string
	// Interval is the time between checks; it must be positive.
	Interval time.Duration
	// Settings is the normal settings lookup, used for everything the
	// watched files do not provide.
	Settings provider.Settings
	// Read returns the content of a secret file.
	Read func(path string) (string, error)
	// NewProvider creates a provider from the given settings.
	NewProvider func(ctx context.Context, settings provider.Settings) (provider.Provider, error)
	// Provider receives the new providers.
	Provider *provider.Reloadable
	// Credentials receives the new server login.
	Credentials *auth.Credentials

	applied     map[string]string // contents in use
	pending     map[string]string // new contents seen once, waiting to settle
	lastFailure string
}

// Start reads the files once as the contents in use and starts checking
// them in the background. The returned function stops the checks and waits
// until a running check has ended; it can be called more than once.
func (w *Watcher) Start(ctx context.Context) (stop func(), err error) {
	if w.Interval <= 0 {
		return nil, fmt.Errorf("reload interval must be positive")
	}
	current, err := w.readAll()
	if err != nil {
		return nil, err
	}
	w.applied = current

	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(w.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.Check(ctx)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(cancel)
		<-done
	}, nil
}

// Init sets the contents in use without starting a goroutine. Tests drive
// the watcher with Init and Check.
func (w *Watcher) Init() error {
	current, err := w.readAll()
	if err != nil {
		return err
	}
	w.applied = current
	return nil
}

// Check runs one check. A change is applied when it is seen unchanged by
// two consecutive checks.
func (w *Watcher) Check(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	current, err := w.readAll()
	if err != nil {
		w.pending = nil
		w.fail(err.Error())
		return
	}
	if maps.Equal(current, w.applied) {
		w.pending = nil
		w.lastFailure = ""
		return
	}
	if !maps.Equal(current, w.pending) {
		w.pending = current // wait for the next check
		return
	}

	createCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	settings := w.snapshot(current)
	next, err := w.NewProvider(createCtx, settings)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		w.fail(fmt.Sprintf("cannot create the %s provider from the new secrets: %v", w.Provider.Name(), err))
		return
	}
	if err := w.Provider.Swap(next); err != nil {
		return // closed during shutdown; Swap released the new provider
	}
	w.Credentials.Set(settings("AUTH_USERNAME"), settings("AUTH_PASSWORD"))

	changed := changedNames(w.applied, current)
	recovered := w.lastFailure != ""
	w.applied, w.pending, w.lastFailure = current, nil, ""
	slog.Info("reloaded secrets", "settings", strings.Join(changed, ","), "after_failure", recovered)
}

// readAll reads every watched file.
func (w *Watcher) readAll() (map[string]string, error) {
	values := make(map[string]string, len(w.Files))
	for _, name := range slices.Sorted(maps.Keys(w.Files)) {
		value, err := w.Read(w.Files[name])
		if err != nil {
			return nil, fmt.Errorf("%s_FILE: %w", name, err)
		}
		values[name] = value
	}
	return values, nil
}

// snapshot returns a lookup that answers the watched settings with the
// given values and everything else from the normal lookup.
func (w *Watcher) snapshot(values map[string]string) provider.Settings {
	return func(name string) string {
		if value, ok := values[name]; ok {
			return value
		}
		return w.Settings(name)
	}
}

// fail logs a failure once until it changes or is resolved.
func (w *Watcher) fail(message string) {
	if message == w.lastFailure {
		return
	}
	w.lastFailure = message
	slog.Warn("secrets not reloaded, the running credentials stay in use", "reason", message)
}

func changedNames(old, current map[string]string) []string {
	var names []string
	for name, value := range current {
		if old[name] != value {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
