package cloudflare

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const testToken = "test-token-do-not-log"

// fakeAPI is an in-memory Cloudflare API v4 for the calls the provider
// makes: list zones, list records and the atomic batch endpoint.
type fakeAPI struct {
	mu       sync.Mutex
	zones    map[string]string               // zone ID -> zone name
	records  map[string]map[string]dnsRecord // zone ID -> record ID -> record
	nextID   int
	pageSize int // records per page, at most the requested per_page

	zoneCalls   int
	recordCalls int
	batches     []batch

	// beforeBatch runs at the start of a batch request, without the lock.
	beforeBatch func()
	// failBatch makes every batch fail with this error.
	failBatch *apiError
}

func newFakeAPI(t *testing.T) (*fakeAPI, *httptest.Server) {
	t.Helper()
	api := &fakeAPI{zones: map[string]string{}, records: map[string]map[string]dnsRecord{}, pageSize: 100}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	return api, server
}

func (f *fakeAPI) addZone(id, name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.zones[id] = name
	f.records[id] = map[string]dnsRecord{}
}

func (f *fakeAPI) add(zoneID string, r dnsRecord) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	r.ID = fmt.Sprintf("rec%03d", f.nextID)
	f.records[zoneID][r.ID] = r
	return r.ID
}

// all returns the records of a name and type, ordered by ID.
func (f *fakeAPI) all(zoneID, name, recordType string) []dnsRecord {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.matching(zoneID, name, recordType)
}

func (f *fakeAPI) matching(zoneID, name, recordType string) []dnsRecord {
	var ids []string
	for id, r := range f.records[zoneID] {
		if strings.EqualFold(r.Name, name) && r.Type == recordType {
			ids = append(ids, id)
		}
	}
	sortStrings(ids)
	result := make([]dnsRecord, len(ids))
	for i, id := range ids {
		result[i] = f.records[zoneID][id]
	}
	return result
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func reply(w http.ResponseWriter, status int, result any, info map[string]int, errs ...apiError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := map[string]any{"success": len(errs) == 0, "errors": errs, "messages": []any{}, "result": result}
	if errs == nil {
		body["errors"] = []apiError{}
	}
	if info != nil {
		body["result_info"] = info
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+testToken {
		reply(w, http.StatusForbidden, nil, nil, apiError{Code: 10000, Message: "Authentication error"})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case r.Method == http.MethodGet && len(parts) == 1 && parts[0] == "zones":
		f.listZones(w, r)
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "zones" && parts[2] == "dns_records":
		f.listRecords(w, r, parts[1])
	case r.Method == http.MethodPost && len(parts) == 4 && parts[0] == "zones" && parts[2] == "dns_records" && parts[3] == "batch":
		f.batch(w, r, parts[1])
	default:
		reply(w, http.StatusNotFound, nil, nil, apiError{Code: 7003, Message: "No route for the URI"})
	}
}

func (f *fakeAPI) listZones(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.zoneCalls++
	type zone struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	result := []zone{}
	for id, name := range f.zones {
		if name == r.URL.Query().Get("name") {
			result = append(result, zone{id, name})
		}
	}
	reply(w, http.StatusOK, result, map[string]int{"page": 1, "total_pages": 1})
}

func (f *fakeAPI) listRecords(w http.ResponseWriter, r *http.Request, zoneID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recordCalls++
	if _, ok := f.zones[zoneID]; !ok {
		reply(w, http.StatusNotFound, nil, nil, apiError{Code: 7003, Message: "Could not route to /zones/" + zoneID})
		return
	}
	q := r.URL.Query()
	all := f.matching(zoneID, q.Get("name.exact"), q.Get("type"))
	size := f.pageSize
	if n, _ := strconv.Atoi(q.Get("per_page")); n > 0 && n < size {
		size = n
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	pages := (len(all) + size - 1) / size
	start, end := (page-1)*size, page*size
	if start > len(all) {
		start = len(all)
	}
	if end > len(all) {
		end = len(all)
	}
	reply(w, http.StatusOK, all[start:end], map[string]int{"page": page, "total_pages": pages})
}

func (f *fakeAPI) batch(w http.ResponseWriter, r *http.Request, zoneID string) {
	if f.beforeBatch != nil {
		f.beforeBatch()
	}
	var b batch
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		reply(w, http.StatusBadRequest, nil, nil, apiError{Code: 9207, Message: "Request body is invalid."})
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batches = append(f.batches, b)
	if f.failBatch != nil {
		reply(w, http.StatusBadRequest, nil, nil, *f.failBatch)
		return
	}
	// Apply to a copy and commit only if every operation succeeds.
	next := map[string]dnsRecord{}
	for id, rec := range f.records[zoneID] {
		next[id] = rec
	}
	for _, d := range b.Deletes {
		if _, ok := next[d.ID]; !ok {
			reply(w, http.StatusNotFound, nil, nil, apiError{Code: 81044, Message: "Record does not exist."})
			return
		}
		delete(next, d.ID)
	}
	for _, p := range b.Posts {
		if p.TTL != autoTTL && (p.TTL < 60 || p.TTL > 86400) {
			reply(w, http.StatusBadRequest, nil, nil, apiError{Code: 9021, Message: "TTL must be between 60 and 86400 seconds, or 1 for Automatic."})
			return
		}
		f.nextID++
		p.ID = fmt.Sprintf("rec%03d", f.nextID)
		next[p.ID] = p
	}
	f.records[zoneID] = next
	reply(w, http.StatusOK, map[string]any{}, nil)
}
