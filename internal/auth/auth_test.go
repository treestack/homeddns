package auth

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/metrics"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time          { return c.now }
func (c *clock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newClock() *clock { return &clock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)} }

func TestLimiterBlocksAfterMaxFailures(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	addr := netip.MustParseAddr("198.51.0.10")
	for i := 0; i < MaxFailures-1; i++ {
		limiter.Fail(addr)
	}
	if limiter.Blocked(addr) {
		t.Fatal("blocked before the limit")
	}
	limiter.Fail(addr)
	if !limiter.Blocked(addr) {
		t.Fatal("not blocked at the limit")
	}
	if limiter.Blocked(netip.MustParseAddr("198.51.0.11")) {
		t.Fatal("other address blocked")
	}
	c.Advance(Window - time.Second)
	if !limiter.Blocked(addr) {
		t.Fatal("unblocked before the window ended")
	}
	c.Advance(time.Second)
	if limiter.Blocked(addr) {
		t.Fatal("still blocked after the window")
	}
}

func TestLimiterResetAndNewWindow(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	addr := netip.MustParseAddr("198.51.0.10")
	for i := 0; i < MaxFailures-1; i++ {
		limiter.Fail(addr)
	}
	limiter.Reset(addr)
	limiter.Fail(addr)
	if limiter.Blocked(addr) {
		t.Fatal("reset did not clear the count")
	}

	// Failures in an expired window start a new count.
	for i := 0; i < MaxFailures-1; i++ {
		limiter.Fail(addr)
	}
	c.Advance(Window)
	limiter.Fail(addr)
	if limiter.Blocked(addr) {
		t.Fatal("failures from an expired window still count")
	}
}

func TestLimiterCountsIPv6Per64(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	for i := 0; i < MaxFailures; i++ {
		limiter.Fail(netip.AddrFrom16([16]byte{0x2a, 0x01, 0x04, 0xf8, 0, 1, 0, 2, 15: byte(i + 1)}))
	}
	if !limiter.Blocked(netip.MustParseAddr("2a01:4f8:1:2::99")) {
		t.Fatal("rotating addresses in one /64 not blocked")
	}
	if limiter.Blocked(netip.MustParseAddr("2a01:4f8:1:3::1")) {
		t.Fatal("neighbouring /64 blocked")
	}
	limiter.Reset(netip.MustParseAddr("2a01:4f8:1:2::abcd"))
	if limiter.Blocked(netip.MustParseAddr("2a01:4f8:1:2::99")) {
		t.Fatal("reset from the same /64 did not clear the count")
	}
}

func TestLimiterCountsIPv4PerAddress(t *testing.T) {
	limiter := NewLimiter(newClock().Now)
	for i := 0; i < MaxFailures; i++ {
		limiter.Fail(netip.MustParseAddr("198.51.0.10"))
	}
	if limiter.Blocked(netip.MustParseAddr("198.51.0.11")) {
		t.Fatal("neighbouring IPv4 address blocked")
	}
}

func TestLimiterPrunesExpiredEntries(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	for i := 0; i < 2000; i++ {
		limiter.Fail(netip.AddrFrom4([4]byte{198, 51, byte(i >> 8), byte(i)}))
	}
	c.Advance(Window)
	limiter.Fail(netip.MustParseAddr("2a01:4f8::1"))
	if got := limiter.size(); got != 1 {
		t.Fatalf("size after pruning = %d, want 1", got)
	}
}

func TestLimiterPrunesAtMostOncePerInterval(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	early := netip.MustParseAddr("198.51.0.10")
	late := netip.MustParseAddr("198.51.0.11")
	limiter.Fail(early) // t0
	c.Advance(30 * time.Second)
	limiter.Fail(late) // t0+30s
	c.Advance(Window - 30*time.Second)
	limiter.Fail(netip.MustParseAddr("198.51.0.12")) // t0+15m: prunes early, not late
	if limiter.entries[limitKey(early)] != nil || limiter.entries[limitKey(late)] == nil {
		t.Fatal("first prune removed the wrong entries")
	}
	c.Advance(45 * time.Second)
	// late has expired, but the last prune was 45 s ago.
	limiter.Fail(netip.MustParseAddr("198.51.0.13"))
	if limiter.entries[limitKey(late)] == nil {
		t.Fatal("pruned again within the interval")
	}
	c.Advance(pruneInterval - 45*time.Second)
	limiter.Fail(netip.MustParseAddr("198.51.0.14"))
	if limiter.entries[limitKey(late)] != nil {
		t.Fatal("expired entry kept after the interval")
	}
}

func TestLimiterCap(t *testing.T) {
	c := newClock()
	limiter := NewLimiter(c.Now)
	first := netip.MustParseAddr("2a01:4f8:ffff:ffff::1")
	limiter.Fail(first)
	for i := 0; i < 5000; i++ {
		c.Advance(time.Millisecond)
		limiter.Fail(netip.AddrFrom4([4]byte{198, 51, byte(i >> 8), byte(i)}))
	}
	if got := limiter.size(); got != maxEntries {
		t.Fatalf("size = %d, want %d", got, maxEntries)
	}
	last := netip.AddrFrom4([4]byte{198, 51, byte(4999 >> 8), byte(4999 & 0xff)})
	for i := 1; i < MaxFailures; i++ {
		limiter.Fail(last)
	}
	if !limiter.Blocked(last) {
		t.Fatal("newest client's failures not counted")
	}
	if limiter.entries[limitKey(first)] != nil {
		t.Fatal("oldest client not evicted")
	}
}

type harness struct {
	handler http.Handler
	clock   *clock
	logs    *bytes.Buffer
	reached int
}

func newHarness(t *testing.T, trusted string) *harness {
	t.Helper()
	return newHeaderHarness(t, trusted, "")
}

func newHeaderHarness(t *testing.T, trusted, userHeader string) *harness {
	t.Helper()
	h := &harness{clock: newClock(), logs: &bytes.Buffer{}}
	logging.Init(h.logs)
	t.Cleanup(func() { logging.Init(os.Stderr) })
	prefixes, _ := clientip.ParsePrefixes(trusted)
	h.handler = Middleware(Config{
		Username:       "dyndns",
		Password:       "correct horse",
		Resolver:       clientip.Resolver{Trusted: prefixes},
		Limiter:        NewLimiter(h.clock.Now),
		UserHeader:     userHeader,
		UserHeaderPath: "/status",
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.reached++
		w.WriteHeader(http.StatusOK)
	}))
	return h
}

func (h *harness) do(remote, forwarded, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/nic/update?hostname=home.example.com", nil)
	req.RemoteAddr = remote
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func basic(user, password string) string {
	req := httptest.NewRequest("GET", "/", nil)
	req.SetBasicAuth(user, password)
	return req.Header.Get("Authorization")
}

func TestMiddlewareCredentials(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{"correct", basic("dyndns", "correct horse"), http.StatusOK},
		{"wrong password", basic("dyndns", "wrong"), http.StatusUnauthorized},
		{"wrong username", basic("admin", "correct horse"), http.StatusUnauthorized},
		{"missing header", "", http.StatusUnauthorized},
		{"malformed base64", "Basic not-base64!", http.StatusUnauthorized},
		{"no colon", "Basic " + "ZHluZG5z", http.StatusUnauthorized},
		{"bearer", "Bearer abc", http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, "")
			rec := h.do("198.51.0.10:4711", "", test.authorization)
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d", rec.Code, test.want)
			}
			if test.want == http.StatusUnauthorized {
				if got := rec.Header().Get("WWW-Authenticate"); got != `Basic realm="DynDNS"` {
					t.Errorf("WWW-Authenticate = %q", got)
				}
				if h.reached != 0 {
					t.Error("handler reached without valid credentials")
				}
			}
		})
	}
}

func TestMiddlewarePlainTextPassword(t *testing.T) {
	h := newHarness(t, "")
	h.handler = Middleware(Config{Username: "u", Password: "$2y$10$abc", Limiter: NewLimiter(time.Now)},
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if rec := h.do("198.51.0.10:1", "", basic("u", "$2y$10$abc")); rec.Code != http.StatusOK {
		t.Fatalf("hash-looking password not compared as text: %d", rec.Code)
	}
}

func TestMiddlewareRateLimit(t *testing.T) {
	h := newHarness(t, "")
	for i := 0; i < MaxFailures; i++ {
		h.do("198.51.0.10:4711", "", basic("dyndns", fmt.Sprintf("guess-%d", i)))
	}
	rec := h.do("198.51.0.10:4711", "", basic("dyndns", "correct horse"))
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "900" {
		t.Fatalf("status = %d, Retry-After = %q; want 429 and 900", rec.Code, rec.Header().Get("Retry-After"))
	}
	if h.reached != 0 {
		t.Fatal("blocked client reached the handler")
	}

	h.clock.Advance(Window)
	if rec := h.do("198.51.0.10:4711", "", basic("dyndns", "correct horse")); rec.Code != http.StatusOK {
		t.Fatalf("still blocked after the window: %d", rec.Code)
	}
}

func TestMiddlewareSuccessResets(t *testing.T) {
	h := newHarness(t, "")
	for i := 0; i < MaxFailures-1; i++ {
		h.do("198.51.0.10:4711", "", basic("dyndns", "wrong"))
	}
	h.do("198.51.0.10:4711", "", basic("dyndns", "correct horse"))
	h.do("198.51.0.10:4711", "", basic("dyndns", "wrong"))
	if rec := h.do("198.51.0.10:4711", "", basic("dyndns", "correct horse")); rec.Code != http.StatusOK {
		t.Fatalf("status = %d after reset, want 200", rec.Code)
	}
}

func TestMiddlewareLimitsPerForwardedClient(t *testing.T) {
	h := newHarness(t, "10.0.0.0/8")
	for i := 0; i < MaxFailures; i++ {
		h.do("10.0.0.2:4711", "198.51.0.10", basic("dyndns", "wrong"))
	}
	if rec := h.do("10.0.0.2:4711", "198.51.0.10", basic("dyndns", "correct horse")); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("guessing client not blocked: %d", rec.Code)
	}
	if rec := h.do("10.0.0.2:4711", "198.51.0.20", basic("dyndns", "correct horse")); rec.Code != http.StatusOK {
		t.Fatalf("other client behind the same proxy blocked: %d", rec.Code)
	}
}

func TestMiddlewareLimitsRotatingIPv6Behind(t *testing.T) {
	h := newHarness(t, "10.0.0.0/8")
	for i := 0; i < MaxFailures; i++ {
		h.do("10.0.0.2:4711", fmt.Sprintf("2a01:4f8:1:2::%x", i+1), basic("dyndns", "wrong"))
	}
	if rec := h.do("10.0.0.2:4711", "2a01:4f8:1:2::99", basic("dyndns", "correct horse")); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("rotating IPv6 client not blocked: %d", rec.Code)
	}
	if rec := h.do("10.0.0.2:4711", "2a01:4f8:1:3::1", basic("dyndns", "correct horse")); rec.Code != http.StatusOK {
		t.Fatalf("neighbouring /64 blocked: %d", rec.Code)
	}
}

func TestMiddlewareLogsWithoutCredentials(t *testing.T) {
	h := newHarness(t, "")
	h.do("198.51.0.10:4711", "", basic("dyndns", "supplied-guess"))
	out := h.logs.String()
	if !strings.Contains(out, "level=WARN") || !strings.Contains(out, "198.51.0.10") {
		t.Errorf("failed login not logged with client address:\n%s", out)
	}
	if strings.Contains(out, "supplied-guess") || strings.Contains(out, "correct horse") {
		t.Errorf("credentials in log:\n%s", out)
	}
}

func (h *harness) doHeader(remote, value string) *httptest.ResponseRecorder {
	return h.doHeaderPath("/status", remote, value)
}

func (h *harness) doHeaderPath(path, remote, value string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.RemoteAddr = remote
	req.Header.Set("Remote-User", value)
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func TestMiddlewareUserHeader(t *testing.T) {
	tests := []struct {
		name       string
		userHeader string
		remote     string
		value      string
		want       int
	}{
		{"trusted proxy", "Remote-User", "10.0.0.2:4711", "alice", http.StatusOK},
		{"untrusted peer", "Remote-User", "203.0.0.5:4711", "alice", http.StatusUnauthorized},
		{"empty value", "Remote-User", "10.0.0.2:4711", "  ", http.StatusUnauthorized},
		{"setting unset", "", "10.0.0.2:4711", "alice", http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHeaderHarness(t, "10.0.0.0/8", test.userHeader)
			rec := h.doHeader(test.remote, test.value)
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d", rec.Code, test.want)
			}
			if test.want == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") != `Basic realm="DynDNS"` {
				t.Errorf("WWW-Authenticate = %q", rec.Header().Get("WWW-Authenticate"))
			}
		})
	}
}

func TestMiddlewareUserHeaderNeedsLiteralPath(t *testing.T) {
	for _, path := range []string{"/%73tatus", "/%73%74atus", "/sta%74us"} {
		t.Run(path, func(t *testing.T) {
			h := newHeaderHarness(t, "10.0.0.0/8", "Remote-User")
			rec := h.doHeaderPath(path, "10.0.0.2:4711", "alice")
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != `Basic realm="DynDNS"` {
				t.Fatalf("status = %d, WWW-Authenticate = %q; want 401 with the header", rec.Code, rec.Header().Get("WWW-Authenticate"))
			}
			if h.reached != 0 {
				t.Fatal("handler reached through an encoded path")
			}
		})
	}
}

func TestMiddlewareUserHeaderWithoutPathFailsClosed(t *testing.T) {
	h := newHarness(t, "10.0.0.0/8")
	prefixes, _ := clientip.ParsePrefixes("10.0.0.0/8")
	h.handler = Middleware(Config{
		Username: "dyndns", Password: "correct horse",
		Resolver:   clientip.Resolver{Trusted: prefixes},
		Limiter:    NewLimiter(h.clock.Now),
		UserHeader: "Remote-User",
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if rec := h.doHeader("10.0.0.2:4711", "alice"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("header honoured without UserHeaderPath: %d", rec.Code)
	}
}

func TestMiddlewareUserHeaderKeepsBasic(t *testing.T) {
	h := newHeaderHarness(t, "10.0.0.0/8", "Remote-User")
	if rec := h.do("10.0.0.2:4711", "", basic("dyndns", "correct horse")); rec.Code != http.StatusOK {
		t.Fatalf("Basic credentials rejected with the header configured: %d", rec.Code)
	}
}

func TestMiddlewareUserHeaderLogsUserAtDebug(t *testing.T) {
	h := newHeaderHarness(t, "10.0.0.0/8", "Remote-User")
	logging.SetLevel("debug")
	t.Cleanup(func() { logging.SetLevel("info") })
	h.doHeader("10.0.0.2:4711", "alice")
	if !strings.Contains(h.logs.String(), "alice") {
		t.Fatalf("user not logged at debug: %q", h.logs.String())
	}
}

func TestMiddlewareUserHeaderRespectsLimit(t *testing.T) {
	h := newHeaderHarness(t, "10.0.0.0/8", "Remote-User")
	for i := 0; i < MaxFailures-1; i++ {
		h.do("10.0.0.2:4711", "203.0.0.5", basic("dyndns", "wrong"))
	}
	// A header login must not reset the count.
	reqOK := httptest.NewRequest("GET", "/status", nil)
	reqOK.RemoteAddr = "10.0.0.2:4711"
	reqOK.Header.Set("X-Forwarded-For", "203.0.0.5")
	reqOK.Header.Set("Remote-User", "alice")
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, reqOK)
	if rec.Code != http.StatusOK {
		t.Fatalf("header login below the limit: %d", rec.Code)
	}
	h.do("10.0.0.2:4711", "203.0.0.5", basic("dyndns", "wrong"))

	rec = httptest.NewRecorder()
	h.handler.ServeHTTP(rec, reqOK)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "900" {
		t.Fatalf("status = %d, Retry-After = %q; want 429 and 900", rec.Code, rec.Header().Get("Retry-After"))
	}
}

func TestReplacedCredentials(t *testing.T) {
	h := newHarness(t, "")
	creds := NewCredentials("dyndns", "old-password")
	limiter := NewLimiter(h.clock.Now)
	h.handler = Middleware(Config{Credentials: creds, Limiter: limiter},
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	if rec := h.do("198.51.0.10:1", "", basic("dyndns", "old-password")); rec.Code != http.StatusOK {
		t.Fatalf("old password before the change: %d", rec.Code)
	}
	creds.Set("router", "new-password")
	if rec := h.do("198.51.0.10:1", "", basic("dyndns", "old-password")); rec.Code != http.StatusUnauthorized {
		t.Errorf("old credentials after the change: %d, want 401", rec.Code)
	}
	if rec := h.do("198.51.0.10:1", "", basic("router", "new-password")); rec.Code != http.StatusOK {
		t.Errorf("new credentials after the change: %d, want 200", rec.Code)
	}
}

func TestBlockedClientStaysBlockedAfterReplacement(t *testing.T) {
	h := newHarness(t, "")
	creds := NewCredentials("dyndns", "old-password")
	h.handler = Middleware(Config{Credentials: creds, Limiter: NewLimiter(h.clock.Now)},
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for i := 0; i < MaxFailures; i++ {
		h.do("198.51.0.10:1", "", basic("dyndns", fmt.Sprintf("guess-%d", i)))
	}
	creds.Set("dyndns", "new-password")
	if rec := h.do("198.51.0.10:1", "", basic("dyndns", "new-password")); rec.Code != http.StatusTooManyRequests {
		t.Errorf("blocked client after the change: %d, want 429", rec.Code)
	}
}

func TestMiddlewareCountsFailuresAndBlocks(t *testing.T) {
	h := newHarness(t, "")
	counters := metrics.New()
	h.handler = Middleware(Config{Username: "dyndns", Password: "correct horse", Limiter: NewLimiter(h.clock.Now), Metrics: counters},
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for i := 0; i < MaxFailures; i++ {
		h.do("198.51.0.10:1", "", basic("dyndns", "wrong"))
	}
	h.do("198.51.0.10:1", "", basic("dyndns", "correct horse")) // blocked
	h.do("198.51.0.20:1", "", basic("dyndns", "correct horse")) // success, not counted
	var out strings.Builder
	if err := metrics.Write(&out, counters, nil, "test", time.Time{}); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"homeddns_failed_logins_total 10\n", "homeddns_blocked_requests_total 1\n"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("missing %q in:\n%s", line, out.String())
		}
	}
}
