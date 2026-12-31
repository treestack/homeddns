package netcup

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/provider/providertest"
)

var ctx = context.Background()

func settings(values map[string]string) provider.Settings {
	return func(name string) string { return values[name] }
}

func TestCredentialsFromSettings(t *testing.T) {
	creds, err := loadCredentials(settings(map[string]string{
		settingCustomer: "12345", settingKey: "k", settingPassword: "p",
	}))
	if err != nil || creds != (credentials{"12345", "k", "p"}) {
		t.Fatalf("creds = %+v, %v", creds, err)
	}
}

func TestCredentialsFileIgnored(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.MkdirAll(filepath.Join(home, ".homeddns"), 0o700)
	os.WriteFile(filepath.Join(home, ".homeddns", "netcup_credentials"), []byte("api_key = file-key\napi_password = file-pass\n"), 0o600)
	if _, err := loadCredentials(settings(map[string]string{settingCustomer: "12345"})); err == nil {
		t.Fatal("credentials file still read")
	}
}

func TestCredentialsIncomplete(t *testing.T) {
	_, err := loadCredentials(settings(map[string]string{settingKey: "secret-key"}))
	if err == nil {
		t.Fatal("incomplete credentials accepted")
	}
	for _, want := range []string{settingCustomer, settingKey, settingPassword, "_FILE"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
	if strings.Contains(err.Error(), "secret-key") || strings.Contains(err.Error(), "netcup_credentials") {
		t.Errorf("error contains a credential or the old file: %v", err)
	}
}

func TestFactoryRegistered(t *testing.T) {
	if _, err := provider.Default.Resolve(Name); err != nil {
		t.Fatalf("netcup_ccp not registered: %v", err)
	}
	p, err := provider.Default.New(ctx, Name, settings(map[string]string{
		settingCustomer: "1", settingKey: "k", settingPassword: "p",
	}))
	if err != nil || p.Name() != Name {
		t.Fatalf("New = %v, %v", p, err)
	}
}

func TestContract(t *testing.T) {
	providertest.RunContract(t, func(t *testing.T) provider.Provider { return newFakeAPI(t).client() })
}

func TestWaitingForSessionRespectsDeadline(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	// Another call holds the session.
	if err := client.acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer client.release()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := client.records(ctx, "example.com")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("records = %v, want a deadline error", err)
	}
	if waited := time.Since(start); waited > time.Second {
		t.Fatalf("waited %v after the deadline", waited)
	}
	if n := api.count("login") + api.count("infoDnsRecords"); n != 0 {
		t.Fatalf("%d API calls sent while waiting", n)
	}
}

func TestSessionReused(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	client.now = func() time.Time { return now }

	client.Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10"})
	now = now.Add(2 * time.Minute)
	client.Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.20"})
	if api.count("login") != 1 {
		t.Fatalf("logins = %d, want 1", api.count("login"))
	}

	now = now.Add(11 * time.Minute)
	client.records(ctx, "example.com")
	if api.count("login") != 2 {
		t.Fatalf("idle session not replaced: logins = %d, want 2", api.count("login"))
	}
}

func TestConcurrentFirstUse(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client.records(ctx, "example.com")
		}()
	}
	wg.Wait()
	if api.count("login") != 1 {
		t.Fatalf("logins = %d, want 1", api.count("login"))
	}
}

func TestRetryAfterRejectedSession(t *testing.T) {
	api := newFakeAPI(t, dnsRecord{Hostname: "home", Type: "A", Destination: "198.51.0.10"})
	client := api.client()
	client.records(ctx, "example.com")
	api.expireSessions()

	got, err := client.records(ctx, "example.com")
	if err != nil || len(got) != 1 || got[0].Destination != "198.51.0.10" {
		t.Fatalf("records after expiry = %+v, %v", got, err)
	}
	if api.count("login") != 2 {
		t.Fatalf("logins = %d, want 2", api.count("login"))
	}
}

func TestPersistentRejection(t *testing.T) {
	api := newFakeAPI(t)
	api.rejectAll = true
	_, err := api.client().records(ctx, "example.com")
	if err == nil || !strings.Contains(err.Error(), "infoDnsRecords") {
		t.Fatalf("err = %v, want error naming infoDnsRecords", err)
	}
	if got := api.count("infoDnsRecords"); got != 2 {
		t.Fatalf("infoDnsRecords attempts = %d, want 2", got)
	}
}

func TestRateLimit(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	t.Cleanup(func() { logging.Init(os.Stderr) })

	api := newFakeAPI(t)
	api.rateLimit = true
	_, err := api.client().records(ctx, "example.com")
	if err == nil {
		t.Fatal("rate-limited call succeeded")
	}
	if !strings.Contains(logs.String(), "level=WARN") || !strings.Contains(logs.String(), "rate limit") {
		t.Fatalf("rate limit not logged as warning:\n%s", logs.String())
	}
	if got := api.count("infoDnsRecords"); got != 1 {
		t.Fatalf("rate-limited call retried: %d attempts", got)
	}
	if got := api.count("login"); got != 1 {
		t.Fatalf("new login after rate limit: %d logins", got)
	}
}

func TestHTTPError(t *testing.T) {
	client := newClient(credentials{"1", "k", "p"}, "http://127.0.0.1:1/unreachable")
	_, err := client.records(ctx, "example.com")
	if err == nil || !strings.Contains(err.Error(), "login") {
		t.Fatalf("err = %v, want error naming login", err)
	}
}

func TestLogoutOnClose(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	if err := client.Close(ctx); err != nil || api.count("logout") != 0 {
		t.Fatalf("Close without session: err=%v logouts=%d", err, api.count("logout"))
	}
	client.records(ctx, "example.com")
	if err := client.Close(ctx); err != nil || api.count("logout") != 1 {
		t.Fatalf("Close: err=%v logouts=%d", err, api.count("logout"))
	}
}

func TestUpsertSendsOnlyTheChangedRecord(t *testing.T) {
	var existing []dnsRecord
	for i := 0; i < 11; i++ {
		existing = append(existing, dnsRecord{Hostname: "host" + string(rune('a'+i)), Type: "A", Destination: "198.51.0.1"})
	}
	existing = append(existing, dnsRecord{Hostname: "home", Type: "A", Destination: "198.51.0.10"})
	api := newFakeAPI(t, existing...)
	client := api.client()

	changed, err := client.Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.20", TTL: 60})
	if err != nil || !changed {
		t.Fatalf("Upsert = %v, %v", changed, err)
	}
	sent := api.lastUpdate(t)
	want := dnsRecord{ID: "112", Hostname: "home", Type: "A", Destination: "198.51.0.20"}
	if len(sent.Records) != 1 || sent.Records[0] != want {
		t.Fatalf("sent %+v, want only %+v", sent.Records, want)
	}
}

func TestUpsertNames(t *testing.T) {
	tests := []struct{ name, relative string }{
		{"example.com", "@"},
		{"*.example.com", "*"},
		{"a.b.example.com", "a.b"},
	}
	for _, test := range tests {
		api := newFakeAPI(t)
		if _, err := api.client().Upsert(ctx, "example.com", provider.Record{Name: test.name, Type: "AAAA", Value: "2a01:4f8::10"}); err != nil {
			t.Fatal(err)
		}
		if got := api.lastUpdate(t).Records[0]; got.Hostname != test.relative || got.ID != "" {
			t.Errorf("%s sent as %+v, want new record %q", test.name, got, test.relative)
		}
	}
}

func TestUpsertUnchangedSendsNothing(t *testing.T) {
	api := newFakeAPI(t, dnsRecord{Hostname: "HOME", Type: "a", Destination: "198.51.0.10"})
	changed, err := api.client().Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10"})
	if err != nil || changed || api.count("updateDnsRecords") != 0 {
		t.Fatalf("changed=%v err=%v updates=%d", changed, err, api.count("updateDnsRecords"))
	}
}

func TestUpsertRemovesDuplicates(t *testing.T) {
	tests := []struct {
		name, duplicate, value string
		want                   []dnsRecord
	}{
		{"new address", "198.51.0.11", "198.51.0.20", []dnsRecord{
			{ID: "102", Hostname: "home", Type: "A", Destination: "198.51.0.20"},
			{ID: "103", Hostname: "home", Type: "A", Destination: "198.51.0.11", Delete: true},
		}},
		{"current address", "198.51.0.10", "198.51.0.10", []dnsRecord{
			{ID: "102", Hostname: "home", Type: "A", Destination: "198.51.0.10"},
			{ID: "103", Hostname: "home", Type: "A", Destination: "198.51.0.10", Delete: true},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI(t,
				dnsRecord{Hostname: "home", Type: "AAAA", Destination: "2a01:4f8::10"},
				dnsRecord{Hostname: "home", Type: "A", Destination: "198.51.0.10"},
				dnsRecord{Hostname: "HOME", Type: "a", Destination: test.duplicate},
				dnsRecord{Hostname: "office", Type: "A", Destination: "198.51.0.10"},
			)
			changed, err := api.client().Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: test.value})
			if err != nil || !changed {
				t.Fatalf("Upsert = %v, %v; want changed", changed, err)
			}
			if api.count("updateDnsRecords") != 1 {
				t.Fatalf("%d updateDnsRecords calls, want 1", api.count("updateDnsRecords"))
			}
			sent := api.lastUpdate(t).Records
			if len(sent) != len(test.want) {
				t.Fatalf("sent %+v, want %+v", sent, test.want)
			}
			for i := range sent {
				// The duplicate is sent back as listed, so its name keeps the API's spelling.
				sent[i].Hostname = strings.ToLower(sent[i].Hostname)
				sent[i].Type = strings.ToUpper(sent[i].Type)
				if sent[i] != test.want[i] {
					t.Fatalf("sent %+v, want %+v", sent, test.want)
				}
			}

			// The next update finds a single record and sends nothing.
			changed, err = api.client().Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: test.value})
			if err != nil || changed || api.count("updateDnsRecords") != 1 {
				t.Fatalf("second Upsert = %v, %v with %d updates; want unchanged", changed, err, api.count("updateDnsRecords"))
			}
		})
	}
}

func TestUpsertIgnoresTTL(t *testing.T) {
	api := newFakeAPI(t)
	api.client().Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10", TTL: 60})
	api.mu.Lock()
	defer api.mu.Unlock()
	// The record type has no TTL field; make sure nothing TTL-like was added.
	if r := api.updates[0].Records[0]; r != (dnsRecord{Hostname: "home", Type: "A", Destination: "198.51.0.10"}) {
		t.Fatalf("sent %+v", r)
	}
}

func TestSecretsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	logging.SetLevel("debug")
	t.Cleanup(func() { logging.Init(os.Stderr); logging.SetLevel("info") })

	api := newFakeAPI(t)
	client := api.client()
	client.Upsert(ctx, "example.com", provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10"})
	api.expireSessions()
	client.records(ctx, "example.com")
	client.Close(ctx)

	for _, secret := range []string{"the-password", "the-key", "12345", "session-1", "session-2"} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("%q appears in the log:\n%s", secret, logs.String())
		}
	}
}

func TestClassifiedFailures(t *testing.T) {
	api := newFakeAPI(t)
	wrongKey := newClient(credentials{customer: "12345", apiKey: "wrong", password: "the-password"}, api.server.URL)
	_, err := wrongKey.records(ctx, "example.com")
	if got := provider.Classify(err); got != failure.CredentialsRejected {
		t.Errorf("rejected login: %q (%v)", got, err)
	}

	limited := newFakeAPI(t)
	limited.rateLimit = true
	_, err = limited.client().records(ctx, "example.com")
	if got := provider.Classify(err); got != failure.RateLimited {
		t.Errorf("status 4013: %q (%v)", got, err)
	}

	unreachable := newClient(credentials{"1", "k", "p"}, "http://127.0.0.1:1/unreachable")
	_, err = unreachable.records(ctx, "example.com")
	if got := provider.Classify(err); got != failure.ProviderUnreachable {
		t.Errorf("unreachable API: %q (%v)", got, err)
	}

	rejected := newFakeAPI(t)
	rejected.rejectAll = true
	_, err = rejected.client().records(ctx, "example.com")
	if got := provider.Classify(err); got != failure.ProviderError {
		t.Errorf("rejected session call: %q (%v)", got, err)
	}
}
