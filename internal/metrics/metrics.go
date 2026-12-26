// Package metrics counts update results and logins and writes them, with
// the status history, in the Prometheus text exposition format.
//
// The format is written by hand on purpose (see the operations-endpoints
// design): the series are few and mostly derived from the status store.
package metrics

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"

	"github.com/treestack/homeddns/internal/status"
)

// ContentType is the media type of the text exposition format.
const ContentType = "text/plain; version=0.0.4; charset=utf-8"

// resultWords are the update response words, in output order.
var resultWords = []string{"good", "nochg", "notfqdn", "nohost", "911"}

// Counters counts events since the server started. Create them with New.
type Counters struct {
	updates      map[string]*atomic.Uint64 // fixed keys, read-only after New
	failedLogins atomic.Uint64
	blocked      atomic.Uint64
}

// New returns zeroed counters.
func New() *Counters {
	c := &Counters{updates: make(map[string]*atomic.Uint64, len(resultWords))}
	for _, word := range resultWords {
		c.updates[word] = new(atomic.Uint64)
	}
	return c
}

// Update counts one update response; unknown words are ignored.
func (c *Counters) Update(result string) {
	if counter, ok := c.updates[result]; ok {
		counter.Add(1)
	}
}

// FailedLogin counts one failed login.
func (c *Counters) FailedLogin() { c.failedLogins.Add(1) }

// Blocked counts one request rejected by the failed-login limit.
func (c *Counters) Blocked() { c.blocked.Add(1) }

// Write writes all metrics. entries are the status history, version the
// build version and started the server start time.
func Write(w io.Writer, c *Counters, entries []status.Entry, version string, started time.Time) error {
	b := bufio.NewWriter(w)
	header := func(name, kind, help string) {
		fmt.Fprintf(b, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, kind)
	}

	header("homeddns_build_info", "gauge", "Build information; always 1.")
	fmt.Fprintf(b, "homeddns_build_info{version=\"%s\"} 1\n", escape(version))
	header("homeddns_start_time_seconds", "gauge", "Server start time as Unix time.")
	fmt.Fprintf(b, "homeddns_start_time_seconds %d\n", started.Unix())

	header("homeddns_updates_total", "counter", "Update responses since start, by result word.")
	for _, word := range resultWords {
		fmt.Fprintf(b, "homeddns_updates_total{result=\"%s\"} %d\n", word, c.updates[word].Load())
	}
	header("homeddns_failed_logins_total", "counter", "Failed logins since start.")
	fmt.Fprintf(b, "homeddns_failed_logins_total %d\n", c.failedLogins.Load())
	header("homeddns_blocked_requests_total", "counter", "Requests rejected by the failed-login limit since start.")
	fmt.Fprintf(b, "homeddns_blocked_requests_total %d\n", c.blocked.Load())

	header("homeddns_last_update_timestamp_seconds", "gauge", "Time of the last update request per hostname, as Unix time.")
	for _, e := range entries {
		fmt.Fprintf(b, "homeddns_last_update_timestamp_seconds{hostname=\"%s\"} %d\n", escape(e.Hostname), e.Seen.Unix())
	}
	header("homeddns_last_update_success", "gauge", "1 if the last update per hostname succeeded (good or nochg), 0 if it failed.")
	for _, e := range entries {
		success := 1
		if e.Status == status.Failure {
			success = 0
		}
		fmt.Fprintf(b, "homeddns_last_update_success{hostname=\"%s\"} %d\n", escape(e.Hostname), success)
	}
	header("homeddns_last_change_timestamp_seconds", "gauge", "Time of the last record change per hostname, as Unix time; absent until a change was seen.")
	for _, e := range entries {
		if !e.Changed.IsZero() {
			fmt.Fprintf(b, "homeddns_last_change_timestamp_seconds{hostname=\"%s\"} %d\n", escape(e.Hostname), e.Changed.Unix())
		}
	}
	return b.Flush()
}

var labelEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)

// escape escapes a label value as the text format requires.
func escape(value string) string { return labelEscaper.Replace(value) }
