package metrics

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/status"
)

var noon = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func render(t *testing.T, c *Counters, entries []status.Entry) string {
	t.Helper()
	var out strings.Builder
	if err := Write(&out, c, entries, "0.6.1", noon.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func requireLines(t *testing.T, out string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(out, "\n"+line+"\n") && !strings.HasPrefix(out, line+"\n") {
			t.Errorf("missing line %q in:\n%s", line, out)
		}
	}
}

func TestBuildAndStart(t *testing.T) {
	out := render(t, New(), nil)
	requireLines(t, out,
		"# TYPE homeddns_build_info gauge",
		`homeddns_build_info{version="0.6.1"} 1`,
		"# TYPE homeddns_start_time_seconds gauge",
		"homeddns_start_time_seconds 1798282800",
	)
}

func TestEveryMetricHasHelpAndType(t *testing.T) {
	out := render(t, New(), []status.Entry{{Hostname: "home.example.com", Status: status.Good, Seen: noon, Changed: noon}})
	for _, name := range []string{
		"homeddns_build_info", "homeddns_start_time_seconds", "homeddns_updates_total",
		"homeddns_failed_logins_total", "homeddns_blocked_requests_total",
		"homeddns_last_update_timestamp_seconds", "homeddns_last_update_success",
		"homeddns_last_change_timestamp_seconds",
	} {
		if !strings.Contains(out, "# HELP "+name+" ") || !strings.Contains(out, "# TYPE "+name+" ") {
			t.Errorf("%s lacks HELP or TYPE", name)
		}
	}
}

func TestCounters(t *testing.T) {
	c := New()
	c.Update("good")
	c.Update("nohost")
	c.Update("nohost")
	c.Update("unknown") // ignored
	c.FailedLogin()
	c.Blocked()
	c.Blocked()
	out := render(t, c, nil)
	requireLines(t, out,
		"# TYPE homeddns_updates_total counter",
		`homeddns_updates_total{result="good"} 1`,
		`homeddns_updates_total{result="nohost"} 2`,
		`homeddns_updates_total{result="nochg"} 0`,
		`homeddns_updates_total{result="notfqdn"} 0`,
		`homeddns_updates_total{result="911"} 0`,
		"homeddns_failed_logins_total 1",
		"homeddns_blocked_requests_total 2",
	)
	if strings.Contains(out, "unknown") {
		t.Error("unknown result word exported")
	}
}

func TestNilCountersAreNoOps(t *testing.T) {
	var c *Counters
	c.Update("good")
	c.FailedLogin()
	c.Blocked()
	requireLines(t, render(t, c, nil), `homeddns_updates_total{result="good"} 0`, "homeddns_failed_logins_total 0")
}

func TestPerHostname(t *testing.T) {
	entries := []status.Entry{
		{Hostname: "home.example.com", Status: status.Good, Addresses: []netip.Addr{netip.MustParseAddr("198.51.0.10")}, Seen: noon, Changed: noon},
		{Hostname: "nas.example.com", Status: status.Failure, Seen: noon.Add(time.Minute)},
		{Hostname: "quiet.example.com", Status: status.NoChange, Seen: noon},
	}
	out := render(t, New(), entries)
	requireLines(t, out,
		`homeddns_last_update_timestamp_seconds{hostname="home.example.com"} 1798286400`,
		`homeddns_last_update_success{hostname="home.example.com"} 1`,
		`homeddns_last_change_timestamp_seconds{hostname="home.example.com"} 1798286400`,
		`homeddns_last_update_success{hostname="nas.example.com"} 0`,
		`homeddns_last_update_timestamp_seconds{hostname="nas.example.com"} 1798286460`,
		`homeddns_last_update_success{hostname="quiet.example.com"} 1`,
	)
	for _, name := range []string{"nas.example.com", "quiet.example.com"} {
		if strings.Contains(out, `homeddns_last_change_timestamp_seconds{hostname="`+name+`"}`) {
			t.Errorf("change timestamp for %s without a change", name)
		}
	}
}

func TestLabelEscaping(t *testing.T) {
	out := render(t, New(), []status.Entry{{Hostname: "a\"b\\c\nd", Status: status.Good, Seen: noon}})
	requireLines(t, out, `homeddns_last_update_success{hostname="a\"b\\c\nd"} 1`)
}
