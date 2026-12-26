// Package netcup implements the netcup_ccp provider on top of the netcup
// CCP JSON API (login, infoDnsRecords, updateDnsRecords, logout).
package netcup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/provider"
)

// Name is the name the provider is registered under.
const Name = "netcup_ccp"

const (
	defaultEndpoint = "https://ccp.netcup.net/run/webservice/servers/endpoint.php?JSON"
	// netcup ends sessions after 15 minutes without use; a session idle
	// for longer than sessionMaxIdle is replaced before it is used.
	sessionMaxIdle  = 10 * time.Minute
	requestTimeout  = 30 * time.Second
	maxResponseSize = 4 << 20
	// statusRateLimited is the API status for exceeding the request limit.
	statusRateLimited = 4013
)

func init() {
	provider.Register(Name, func(_ context.Context, settings provider.Settings) (provider.Provider, error) {
		creds, err := loadCredentials(settings)
		if err != nil {
			return nil, err
		}
		return newClient(creds, defaultEndpoint), nil
	})
}

// Client is the netcup provider. It keeps one API session for all calls.
type Client struct {
	creds    credentials
	endpoint string
	http     *http.Client
	now      func() time.Time

	// lock guards session and lastUsed and is held for a whole API call. It
	// is a one-slot channel instead of a mutex, so waiting for it stops
	// when the request's context ends.
	lock     chan struct{}
	session  string
	lastUsed time.Time
}

func newClient(creds credentials, endpoint string) *Client {
	return &Client{
		creds:    creds,
		endpoint: endpoint,
		http:     &http.Client{Timeout: requestTimeout},
		now:      time.Now,
		lock:     make(chan struct{}, 1),
	}
}

// acquire takes the session lock, or returns the context's error if it
// ends first. Release with release.
func (c *Client) acquire(ctx context.Context) error {
	select {
	case c.lock <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("netcup: waiting for the API session: %w", ctx.Err())
	}
}

func (c *Client) release() { <-c.lock }

// Name implements provider.Provider.
func (c *Client) Name() string { return Name }

// dnsRecord is a record as the API represents it; Hostname is relative to
// the zone.
type dnsRecord struct {
	ID          string `json:"id,omitempty"`
	Hostname    string `json:"hostname"`
	Type        string `json:"type"`
	Priority    string `json:"priority,omitempty"`
	Destination string `json:"destination"`
	Delete      bool   `json:"deleterecord,omitempty"`
	State       string `json:"state,omitempty"`
}

type dnsRecordSet struct {
	Records []dnsRecord `json:"dnsrecords"`
}

// apiError is a non-success status returned by the API.
type apiError struct {
	action  string
	code    int
	message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("netcup %s failed with status %d: %s", e.action, e.code, e.message)
}

// call sends one action and decodes its response data into result, if
// result is not nil.
func (c *Client) call(ctx context.Context, action string, param map[string]any, result any) error {
	body, err := json.Marshal(map[string]any{"action": action, "param": param})
	if err != nil {
		return fmt.Errorf("encode netcup %s: %w", action, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("netcup %s: %w", action, err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("netcup %s: %w", action, err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize))
	if err != nil {
		return fmt.Errorf("netcup %s: read response: %w", action, err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("netcup %s: HTTP status %d", action, response.StatusCode)
	}

	var envelope struct {
		Status       string          `json:"status"`
		StatusCode   int             `json:"statuscode"`
		ShortMessage string          `json:"shortmessage"`
		LongMessage  string          `json:"longmessage"`
		ResponseData json.RawMessage `json:"responsedata"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("netcup %s: invalid response: %w", action, err)
	}
	if envelope.Status != "success" {
		if envelope.StatusCode == statusRateLimited {
			slog.Warn("netcup API rate limit exceeded", "action", action)
		}
		message := strings.TrimSpace(envelope.ShortMessage + " " + envelope.LongMessage)
		rejected := &apiError{action: action, code: envelope.StatusCode, message: message}
		if envelope.StatusCode == statusRateLimited {
			return provider.Failure(failure.RateLimited, rejected)
		}
		return rejected
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(envelope.ResponseData, result); err != nil {
		return fmt.Errorf("netcup %s: invalid response data: %w", action, err)
	}
	return nil
}

// sessionCall runs an action that needs a session. A missing or idle
// session is replaced first. If the API rejects the call, the session is
// discarded and the call is repeated once with a new one, because an
// expired session looks like any other API error.
func (c *Client) sessionCall(ctx context.Context, action string, param map[string]any, result any) error {
	if err := c.acquire(ctx); err != nil {
		return err
	}
	defer c.release()

	for attempt := 1; ; attempt++ {
		if c.session == "" || c.now().Sub(c.lastUsed) > sessionMaxIdle {
			if err := c.login(ctx); err != nil {
				return err
			}
		}
		param["customernumber"] = c.creds.customer
		param["apikey"] = c.creds.apiKey
		param["apisessionid"] = c.session

		err := c.call(ctx, action, param, result)
		var rejected *apiError
		if !errors.As(err, &rejected) {
			if err == nil {
				c.lastUsed = c.now()
			}
			return err
		}
		c.session = ""
		if attempt == 2 || rejected.code == statusRateLimited {
			return err
		}
		slog.Debug("netcup rejected the call, retrying with a new session", "action", action, "status", rejected.code)
	}
}

// login opens a new session; the caller holds the session lock.
func (c *Client) login(ctx context.Context) error {
	var data struct {
		Session string `json:"apisessionid"`
	}
	err := c.call(ctx, "login", map[string]any{
		"customernumber": c.creds.customer,
		"apikey":         c.creds.apiKey,
		"apipassword":    c.creds.password,
	}, &data)
	var rejected *apiError
	if errors.As(err, &rejected) && rejected.code != statusRateLimited {
		// The API answered and refused the login: wrong customer number,
		// key or password. Transport errors are classified by the core.
		return provider.Failure(failure.CredentialsRejected, err)
	}
	if err != nil {
		return err
	}
	if data.Session == "" {
		return errors.New("netcup login returned no session")
	}
	c.session = data.Session
	c.lastUsed = c.now()
	slog.Debug("netcup session opened")
	return nil
}

func (c *Client) records(ctx context.Context, zone string) ([]dnsRecord, error) {
	var set dnsRecordSet
	if err := c.sessionCall(ctx, "infoDnsRecords", map[string]any{"domainname": zone}, &set); err != nil {
		return nil, err
	}
	return set.Records, nil
}

// find returns the first record with the name and type, compared
// case-insensitively, and optionally the value.
func find(records []dnsRecord, relative, recordType, value string) (dnsRecord, bool) {
	for _, r := range records {
		if strings.EqualFold(r.Hostname, relative) && strings.EqualFold(r.Type, recordType) &&
			(value == "" || r.Destination == value) {
			return r, true
		}
	}
	return dnsRecord{}, false
}

func (c *Client) write(ctx context.Context, zone string, change dnsRecord) error {
	return c.sessionCall(ctx, "updateDnsRecords", map[string]any{
		"domainname":   zone,
		"dnsrecordset": dnsRecordSet{Records: []dnsRecord{change}},
	}, nil)
}

// Get implements provider.Provider. netcup manages TTLs per zone, so the
// returned record has no TTL.
func (c *Client) Get(ctx context.Context, zone, name, recordType string) (provider.Record, error) {
	all, err := c.records(ctx, zone)
	if err != nil {
		return provider.Record{}, err
	}
	found, ok := find(all, hostname.Relative(name, zone), recordType, "")
	if !ok {
		return provider.Record{}, provider.ErrNotFound
	}
	return provider.Record{Name: name, Type: strings.ToUpper(found.Type), Value: found.Destination}, nil
}

// Upsert implements provider.Provider. Only the changed record is sent;
// the requested TTL is ignored because netcup sets TTLs per zone.
func (c *Client) Upsert(ctx context.Context, zone string, record provider.Record) (bool, error) {
	all, err := c.records(ctx, zone)
	if err != nil {
		return false, err
	}
	relative := hostname.Relative(record.Name, zone)
	change := dnsRecord{Hostname: relative, Type: record.Type, Destination: record.Value}
	if existing, ok := find(all, relative, record.Type, ""); ok {
		if existing.Destination == record.Value {
			return false, nil
		}
		change.ID = existing.ID
	}
	if err := c.write(ctx, zone, change); err != nil {
		return false, err
	}
	return true, nil
}

// Delete implements provider.Provider.
func (c *Client) Delete(ctx context.Context, zone string, record provider.Record) error {
	all, err := c.records(ctx, zone)
	if err != nil {
		return err
	}
	existing, ok := find(all, hostname.Relative(record.Name, zone), record.Type, record.Value)
	if !ok {
		return provider.ErrNotFound
	}
	existing.Delete = true
	return c.write(ctx, zone, existing)
}

// Close implements provider.Provider by ending the session, if any.
func (c *Client) Close(ctx context.Context) error {
	if err := c.acquire(ctx); err != nil {
		return err
	}
	defer c.release()
	if c.session == "" {
		return nil
	}
	param := map[string]any{
		"customernumber": c.creds.customer,
		"apikey":         c.creds.apiKey,
		"apisessionid":   c.session,
	}
	c.session = ""
	return c.call(ctx, "logout", param, nil)
}
