package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"time"

	"github.com/treestack/homeddns/internal/metrics"
	"github.com/treestack/homeddns/internal/status"
)

// metricsHandler serves /metrics. store may be nil (no hostnames); started
// is then used as the start time.
func metricsHandler(counters *metrics.Counters, store *status.Store, version string, started time.Time) http.Handler {
	// The start time never changes; read it once instead of per request.
	if store != nil {
		started = store.Started()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		var entries []status.Entry
		if store != nil {
			entries = store.Entries()
		}
		var body bytes.Buffer
		if err := metrics.Write(&body, counters, entries, version, started); err != nil {
			slog.Error("rendering metrics failed", "error", err.Error())
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
		h := w.Header()
		h.Set("Content-Type", metrics.ContentType)
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(body.Bytes())
	})
}
