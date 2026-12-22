package netcup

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

// fakeAPI imitates the netcup CCP JSON endpoint for one zone.
type fakeAPI struct {
	t      *testing.T
	server *httptest.Server

	mu        sync.Mutex
	records   []dnsRecord
	nextID    int
	sessions  map[string]bool
	logins    int
	logouts   int
	actions   []string
	updates   []dnsRecordSet // record sets sent with updateDnsRecords
	rateLimit bool           // answer every session call with the rate-limit status
	rejectAll bool           // reject every session call as if the session expired
}

func newFakeAPI(t *testing.T, records ...dnsRecord) *fakeAPI {
	api := &fakeAPI{t: t, sessions: map[string]bool{}, nextID: 100}
	for _, r := range records {
		api.nextID++
		r.ID = strconv.Itoa(api.nextID)
		api.records = append(api.records, r)
	}
	api.server = httptest.NewServer(http.HandlerFunc(api.handle))
	t.Cleanup(api.server.Close)
	return api
}

func (api *fakeAPI) client() *Client {
	return newClient(credentials{customer: "12345", apiKey: "the-key", password: "the-password"}, api.server.URL)
}

func (api *fakeAPI) expireSessions() {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.sessions = map[string]bool{}
}

func (api *fakeAPI) count(action string) int {
	api.mu.Lock()
	defer api.mu.Unlock()
	n := 0
	for _, a := range api.actions {
		if a == action {
			n++
		}
	}
	return n
}

type apiRequest struct {
	Action string          `json:"action"`
	Param  json.RawMessage `json:"param"`
}

func (api *fakeAPI) handle(w http.ResponseWriter, r *http.Request) {
	var req apiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.t.Errorf("invalid request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var param map[string]json.RawMessage
	json.Unmarshal(req.Param, &param)
	text := func(name string) string {
		var s string
		json.Unmarshal(param[name], &s)
		return s
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	api.actions = append(api.actions, req.Action)

	reply := func(status string, code int, data any) {
		json.NewEncoder(w).Encode(map[string]any{
			"action": req.Action, "status": status, "statuscode": code,
			"shortmessage": status, "longmessage": "", "responsedata": data,
		})
	}

	if req.Action == "login" {
		if text("customernumber") != "12345" || text("apikey") != "the-key" || text("apipassword") != "the-password" {
			reply("error", 4013+1, "")
			return
		}
		api.logins++
		session := fmt.Sprintf("session-%d", api.logins)
		api.sessions[session] = true
		reply("success", 2000, map[string]string{"apisessionid": session})
		return
	}

	if api.rateLimit {
		reply("error", statusRateLimited, "")
		return
	}
	if api.rejectAll || !api.sessions[text("apisessionid")] || text("apikey") != "the-key" || text("customernumber") != "12345" {
		reply("error", 4001, "")
		return
	}

	switch req.Action {
	case "logout":
		delete(api.sessions, text("apisessionid"))
		api.logouts++
		reply("success", 2000, "")
	case "infoDnsRecords":
		if text("domainname") != "example.com" {
			reply("error", 5029, "")
			return
		}
		reply("success", 2000, dnsRecordSet{Records: api.records})
	case "updateDnsRecords":
		var set dnsRecordSet
		json.Unmarshal(param["dnsrecordset"], &set)
		api.updates = append(api.updates, set)
		for _, change := range set.Records {
			api.apply(change)
		}
		reply("success", 2000, dnsRecordSet{Records: api.records})
	default:
		reply("error", 4000, "")
	}
}

func (api *fakeAPI) apply(change dnsRecord) {
	for i, existing := range api.records {
		if change.ID != "" && existing.ID == change.ID {
			if change.Delete {
				api.records = append(api.records[:i], api.records[i+1:]...)
			} else {
				api.records[i] = change
			}
			return
		}
	}
	if change.Delete {
		api.t.Errorf("delete of unknown record %+v", change)
		return
	}
	api.nextID++
	change.ID = strconv.Itoa(api.nextID)
	api.records = append(api.records, change)
}

func (api *fakeAPI) lastUpdate(t *testing.T) dnsRecordSet {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.updates) == 0 {
		t.Fatal("no updateDnsRecords call")
	}
	return api.updates[len(api.updates)-1]
}

func (api *fakeAPI) has(hostname, recordType, destination string) bool {
	api.mu.Lock()
	defer api.mu.Unlock()
	for _, r := range api.records {
		if strings.EqualFold(r.Hostname, hostname) && r.Type == recordType && r.Destination == destination {
			return true
		}
	}
	return false
}
