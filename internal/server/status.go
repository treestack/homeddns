package server

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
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
		current := now()
		view := statusView{Started: current, Version: version}
		var entries []status.Entry
		if store != nil {
			view.Started = store.Started()
			entries = store.Entries()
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
