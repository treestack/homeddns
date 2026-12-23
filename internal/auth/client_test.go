package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/treestack/homeddns/internal/hostname"
)

// testHash hashes with the lowest cost to keep tests fast.
func testHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := HashPassword(password, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func hashedClient(t *testing.T, name, password, hostnames string) Client {
	t.Helper()
	client, err := HashedClient(name, testHash(t, password), hostname.ParseAllowlist(hostnames))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestHashedClientValidation(t *testing.T) {
	for _, hash := range []string{"", "s3cret", "$1$abc", "$2y$10$tooshort", "$argon2id$v=19$m=65536,t=3,p=4$abc"} {
		if _, err := HashedClient("home", hash, nil); err == nil {
			t.Errorf("HashedClient(%q) accepted", hash)
		}
	}
	for _, prefix := range []string{"$2a$", "$2b$", "$2y$"} {
		hash := prefix + strings.TrimPrefix(testHash(t, "s3cret"), "$2a$")
		client, err := HashedClient("home", hash, nil)
		if err != nil || !client.Hashed() || client.Cost() != bcrypt.MinCost {
			t.Errorf("HashedClient(%s…) = %+v, %v", prefix, client, err)
		}
	}
}

// clientHarness serves requests with several clients and records which
// client reached the handler.
func clientHarness(t *testing.T, cfg Config) (*harness, *string) {
	t.Helper()
	h := newHarness(t, "")
	var reached string
	cfg.Limiter = NewLimiter(h.clock.Now)
	h.handler = Middleware(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client, ok := ClientFrom(r.Context())
		if !ok {
			t.Error("no client in the request context")
		}
		reached = client.Name
	}))
	return h, &reached
}

func TestSeveralClients(t *testing.T) {
	h, reached := clientHarness(t, Config{
		Username:  "dyndns",
		Password:  "plain pw",
		Allowlist: hostname.ParseAllowlist("home.example.com"),
		Clients: []Client{
			hashedClient(t, "office", "office pw", "office.example.com"),
			PlainClient("addon", "addon pw", hostname.ParseAllowlist("addon.example.com")),
		},
	})
	tests := []struct {
		user, password string
		want           int
		client         string
	}{
		{"dyndns", "plain pw", http.StatusOK, "dyndns"},
		{"office", "office pw", http.StatusOK, "office"},
		{"addon", "addon pw", http.StatusOK, "addon"},
		{"office", "plain pw", http.StatusUnauthorized, ""},
		{"dyndns", "office pw", http.StatusUnauthorized, ""},
		{"nobody", "office pw", http.StatusUnauthorized, ""},
		{"office", "", http.StatusUnauthorized, ""},
	}
	for _, test := range tests {
		*reached = ""
		rec := h.do("198.51.0.10:4711", "", basic(test.user, test.password))
		if rec.Code != test.want || *reached != test.client {
			t.Errorf("%s/%s: status %d, client %q; want %d, %q", test.user, test.password, rec.Code, *reached, test.want, test.client)
		}
	}
}

func TestClientAllowlistInContext(t *testing.T) {
	var got Client
	h := newHarness(t, "")
	h.handler = Middleware(Config{
		Clients: []Client{hashedClient(t, "office", "pw", "office.example.com,*.lab.example.com")},
		Limiter: NewLimiter(time.Now),
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got, _ = ClientFrom(r.Context()) }))
	h.do("198.51.0.10:1", "", basic("office", "pw"))
	if got.Name != "office" || !got.Allowlist.Allows("a.lab.example.com") || got.Allowlist.Allows("home.example.com") {
		t.Fatalf("client = %+v", got)
	}
}

func TestEveryCheckRunsBcryptWhenHashedClientsExist(t *testing.T) {
	list := newClients([]Client{
		PlainClient("plain", "pw", nil),
		hashedClient(t, "hashed", "pw", "home.example.com"),
	})
	// With all slots taken, every check has to wait for one, which shows
	// that plain-text clients and unknown names also run a bcrypt check.
	for i := 0; i < MaxHashChecks; i++ {
		list.slots <- struct{}{}
	}
	for _, user := range []string{"plain", "hashed", "unknown"} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		_, _, err := list.check(ctx, user, "pw")
		cancel()
		if !errors.Is(err, errBusy) {
			t.Errorf("%s: err = %v, want a wait for a bcrypt slot", user, err)
		}
	}

	plainOnly := newClients([]Client{PlainClient("plain", "pw", nil)})
	for i := 0; i < MaxHashChecks; i++ {
		plainOnly.slots <- struct{}{}
	}
	if _, ok, err := plainOnly.check(context.Background(), "plain", "pw"); err != nil || !ok {
		t.Fatalf("plain-only check = %v, %v; want no bcrypt", ok, err)
	}
}
