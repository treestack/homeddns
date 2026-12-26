package server

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/status"
	"github.com/treestack/homeddns/internal/update"
)

//go:embed status.html
var statusHTML string

var statusPage = template.Must(template.New("status").Parse(statusHTML))

type statusView struct {
	Started   time.Time
	Uptime    string
	Version   string
	Mood      string // body class: "", "failing" or "empty"
	Failing   int
	LatestAgo string
	Entries   []statusRow
}

type statusRow struct {
	Hostname     string
	Label, Class string
	Addresses    []statusAddress
	Seen         time.Time
	SeenAgo      string
	Changed      time.Time
	ChangedAgo   string
	Failure      *statusFailure
}

type statusAddress struct{ Family, Value string }

var statusBadges = map[string][2]string{
	status.Good:     {"Updated", "good"},
	status.NoChange: {"Up to date", "nochg"},
	status.Failure:  {"Failed", "fail"},
}

// statusHandler serves the status page; store may be nil (empty page).
func statusHandler(store *status.Store, version string, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Vary", "Accept")
		current := now()
		view := statusView{Started: current, Version: version}
		var entries []status.Entry
		if store != nil {
			view.Started = store.Started()
			entries = store.Entries()
		}
		if wantsJSON(r.Header.Values("Accept")) {
			writeStatusJSON(w, version, view.Started, entries)
			return
		}
		view.Uptime = duration(current.Sub(view.Started))
		var latest time.Time
		for _, e := range entries {
			if e.Seen.After(latest) {
				latest = e.Seen
			}
			if e.Status == status.Failure {
				view.Failing++
			}
			badge := statusBadges[e.Status]
			row := statusRow{
				Hostname: e.Hostname, Label: badge[0], Class: badge[1],
				Seen: e.Seen.UTC(), SeenAgo: ago(current, e.Seen),
				Changed: e.Changed.UTC(), ChangedAgo: ago(current, e.Changed),
				Failure: newStatusFailure(e, current),
			}
			for _, addr := range e.Addresses {
				family := "IPv6"
				if update.RecordType(addr) == "A" {
					family = "IPv4"
				}
				row.Addresses = append(row.Addresses, statusAddress{family, addr.String()})
			}
			view.Entries = append(view.Entries, row)
		}
		view.LatestAgo = ago(current, latest)
		switch {
		case len(entries) == 0:
			view.Mood = "empty"
		case view.Failing > 0:
			view.Mood = "failing"
		}
		view.Started = view.Started.UTC()

		var body bytes.Buffer
		if err := statusPage.Execute(&body, view); err != nil {
			slog.Error("rendering status page failed", "error", err.Error())
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		_, _ = w.Write(body.Bytes())
	})
}

// ago formats the time from then to now as "just now", "5 min ago",
// "3 h ago" or "2 d ago".
func ago(now, then time.Time) string {
	d := now.Sub(then)
	if d < time.Minute {
		return "just now"
	}
	return duration(d) + " ago"
}

// duration formats d coarsely as "<1 min", "5 min", "3 h" or "2 d".
func duration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "<1 min"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h", int(d/time.Hour))
	default:
		return fmt.Sprintf("%d d", int(d/(24*time.Hour)))
	}
}

// wantsJSON reports whether an Accept header names application/json and
// not text/html. Browsers always name text/html, so they get the page.
func wantsJSON(accept []string) bool {
	var hasJSON, hasHTML bool
	for _, header := range accept {
		for _, part := range strings.Split(header, ",") {
			mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(part))
			if err != nil {
				continue
			}
			switch mediaType {
			case "application/json":
				hasJSON = true
			case "text/html":
				hasHTML = true
			}
		}
	}
	return hasJSON && !hasHTML
}

type statusDocument struct {
	Version   string          `json:"version"`
	Started   time.Time       `json:"started"`
	Hostnames []statusJSONRow `json:"hostnames"`
}

type statusJSONRow struct {
	Hostname    string       `json:"hostname"`
	Status      string       `json:"status"`
	Addresses   []string     `json:"addresses"`
	LastUpdate  time.Time    `json:"last_update"`
	LastChange  *time.Time   `json:"last_change"`
	LastFailure *failureJSON `json:"last_failure"`
}

// writeStatusJSON writes the status history as JSON, in the page's order.
func writeStatusJSON(w http.ResponseWriter, version string, started time.Time, entries []status.Entry) {
	doc := statusDocument{Version: version, Started: started.UTC().Truncate(time.Second), Hostnames: []statusJSONRow{}}
	for _, e := range entries {
		row := statusJSONRow{Hostname: e.Hostname, Status: e.Status, Addresses: []string{}, LastUpdate: e.Seen.UTC().Truncate(time.Second), LastFailure: newFailureJSON(e.LastFailure)}
		for _, addr := range e.Addresses {
			row.Addresses = append(row.Addresses, addr.String())
		}
		if !e.Changed.IsZero() {
			changed := e.Changed.UTC().Truncate(time.Second)
			row.LastChange = &changed
		}
		doc.Hostnames = append(doc.Hostnames, row)
	}
	body, err := json.Marshal(doc)
	if err != nil {
		slog.Error("rendering status JSON failed", "error", err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(append(body, '\n'))
}
