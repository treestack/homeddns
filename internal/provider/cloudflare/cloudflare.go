// Package cloudflare implements the cloudflare provider: A and AAAA records
// in Cloudflare zones, through the Cloudflare API v4 with an API token.
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/provider"
)

// Name is the name the provider is registered under.
const Name = "cloudflare"

const (
	baseURL = "https://api.cloudflare.com/client/v4"
	// defaultTTL is used if a record arrives without a TTL.
	defaultTTL = 60
	// autoTTL is Cloudflare's "automatic" TTL, required for proxied records.
	autoTTL = 1
	// perPage is the page size for record listings.
	perPage = 100
	// maxResponse limits how much of a response is read.
	maxResponse = 4 << 20
)

func init() {
	provider.Register(Name, func(_ context.Context, settings provider.Settings) (provider.Provider, error) {
		return fromSettings(settings)
	})
}

// fromSettings creates the provider from CLOUDFLARE_API_TOKEN and the
// optional CLOUDFLARE_ZONE_ID.
func fromSettings(settings provider.Settings) (*Client, error) {
	token := strings.TrimSpace(settings("CLOUDFLARE_API_TOKEN"))
	if token == "" {
		return nil, errors.New("CLOUDFLARE_API_TOKEN is not set")
	}
	return newClient(baseURL, token, settings("CLOUDFLARE_ZONE_ID"), &http.Client{Timeout: 30 * time.Second}), nil
}

// Client is the Cloudflare provider.
type Client struct {
	base      string
	token     string
	http      *http.Client
	fixedZone string // CLOUDFLARE_ZONE_ID; disables discovery

	mu    sync.Mutex
	zones map[string]string // hostname -> zone ID
}

func newClient(base, token, zoneID string, httpClient *http.Client) *Client {
	return &Client{
		base:      strings.TrimSuffix(base, "/"),
		token:     token,
		http:      httpClient,
		fixedZone: strings.TrimSpace(zoneID),
		zones:     map[string]string{},
	}
}

// Name implements provider.Provider.
func (c *Client) Name() string { return Name }

// Close implements provider.Provider; there is nothing to release.
func (c *Client) Close(context.Context) error { return nil }

// dnsRecord is a Cloudflare DNS record as sent and received.
type dnsRecord struct {
	ID      string   `json:"id,omitempty"`
	Type    string   `json:"type"`
	Name    string   `json:"name"`
	Content string   `json:"content"`
	TTL     int      `json:"ttl"`
	Proxied bool     `json:"proxied"`
	Comment string   `json:"comment,omitempty"`
	Tags    []string `json:"tags,omitempty"`
}

type recordID struct {
	ID string `json:"id"`
}

// batch is the body of the batch endpoint. Cloudflare applies deletes
// before posts, all in one transaction: if one fails, nothing changes.
type batch struct {
	Deletes []recordID  `json:"deletes,omitempty"`
	Posts   []dnsRecord `json:"posts,omitempty"`
}

type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	Success    bool            `json:"success"`
	Errors     []apiError      `json:"errors"`
	Result     json.RawMessage `json:"result"`
	ResultInfo struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

// call sends one API request and decodes the result into out. The token
// only travels in the Authorization header and never appears in errors.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, body, out any) (envelope, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return envelope{}, err
		}
		reader = bytes.NewReader(data)
	}
	target := c.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return envelope{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return envelope{}, err
	}
	defer resp.Body.Close()

	var env envelope
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponse)).Decode(&env); err != nil {
		return envelope{}, fmt.Errorf("HTTP %d: unreadable response", resp.StatusCode)
	}
	if !env.Success || resp.StatusCode >= 300 {
		return envelope{}, responseError(resp.StatusCode, env.Errors)
	}
	if out != nil {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return envelope{}, fmt.Errorf("HTTP %d: unexpected result: %w", resp.StatusCode, err)
		}
	}
	return env, nil
}

func responseError(status int, errs []apiError) error {
	err := fmt.Errorf("HTTP %d", status)
	if len(errs) > 0 {
		parts := make([]string, len(errs))
		for i, e := range errs {
			parts[i] = fmt.Sprintf("%d %s", e.Code, e.Message)
		}
		err = fmt.Errorf("HTTP %d: %s", status, strings.Join(parts, "; "))
	}
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return provider.Failure(failure.CredentialsRejected, err)
	case http.StatusTooManyRequests:
		return provider.Failure(failure.RateLimited, err)
	}
	return err
}

// normalizeName is the form used for comparisons: lower case, no trailing dot.
func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
}

// zoneFor returns the zone ID for a hostname: the fixed zone, or the active
// zone named like the hostname or its longest parent domain. Hits are cached.
func (c *Client) zoneFor(ctx context.Context, name string) (string, error) {
	if c.fixedZone != "" {
		return c.fixedZone, nil
	}
	c.mu.Lock()
	zoneID, cached := c.zones[name]
	c.mu.Unlock()
	if cached {
		return zoneID, nil
	}

	labels := strings.Split(name, ".")
	for i := 0; i < len(labels)-1; i++ {
		if labels[i] == "*" {
			continue
		}
		candidate := strings.Join(labels[i:], ".")
		var zones []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		query := url.Values{"name": {candidate}, "status": {"active"}}
		if _, err := c.call(ctx, http.MethodGet, "/zones", query, nil, &zones); err != nil {
			return "", fmt.Errorf("cloudflare list zones for %s: %w", name, err)
		}
		for _, zone := range zones {
			if normalizeName(zone.Name) == candidate {
				c.mu.Lock()
				c.zones[name] = zone.ID
				c.mu.Unlock()
				return zone.ID, nil
			}
		}
	}
	return "", provider.Failure(failure.ZoneNotFound, fmt.Errorf("cloudflare: no zone for %s", name))
}

// records returns every record with exactly this name and type.
func (c *Client) records(ctx context.Context, zoneID, name, recordType string) ([]dnsRecord, error) {
	var result []dnsRecord
	for page := 1; ; page++ {
		query := url.Values{
			"type":       {recordType},
			"name.exact": {name},
			"per_page":   {strconv.Itoa(perPage)},
			"page":       {strconv.Itoa(page)},
		}
		var found []dnsRecord
		env, err := c.call(ctx, http.MethodGet, "/zones/"+url.PathEscape(zoneID)+"/dns_records", query, nil, &found)
		if err != nil {
			return nil, err
		}
		for _, r := range found {
			if normalizeName(r.Name) == name && strings.EqualFold(r.Type, recordType) {
				result = append(result, r)
			}
		}
		if page >= env.ResultInfo.TotalPages || len(found) == 0 {
			return result, nil
		}
	}
}

// lookup resolves the zone and reads the records of a name and type.
func (c *Client) lookup(ctx context.Context, name, recordType string) (string, []dnsRecord, error) {
	zoneID, err := c.zoneFor(ctx, name)
	if err != nil {
		return "", nil, err
	}
	records, err := c.records(ctx, zoneID, name, recordType)
	if err != nil {
		return "", nil, fmt.Errorf("cloudflare read %s %s: %w", recordType, name, err)
	}
	return zoneID, records, nil
}

func (c *Client) applyBatch(ctx context.Context, zoneID string, b batch) error {
	_, err := c.call(ctx, http.MethodPost, "/zones/"+url.PathEscape(zoneID)+"/dns_records/batch", nil, b, nil)
	return err
}

// sameAddress compares two addresses regardless of their spelling.
func sameAddress(a, b string) bool {
	x, errX := netip.ParseAddr(a)
	y, errY := netip.ParseAddr(b)
	if errX == nil && errY == nil {
		return x == y
	}
	return strings.EqualFold(a, b)
}

// Get implements provider.Provider. It returns the first matching record;
// a proxied record reports TTL 0 (automatic).
func (c *Client) Get(ctx context.Context, _ string, name, recordType string) (provider.Record, error) {
	name, recordType = normalizeName(name), strings.ToUpper(recordType)
	_, records, err := c.lookup(ctx, name, recordType)
	if err != nil {
		return provider.Record{}, err
	}
	if len(records) == 0 {
		return provider.Record{}, provider.ErrNotFound
	}
	r := records[0]
	ttl := r.TTL
	if r.Proxied || ttl == autoTTL {
		ttl = 0
	}
	return provider.Record{Name: name, Type: recordType, Value: r.Content, TTL: ttl}, nil
}

// Upsert implements provider.Provider. Unless the only record already has
// the value, all records of the name and type are replaced by one new
// record in a single batch, keeping the proxy setting, comment and tags of
// the first one.
func (c *Client) Upsert(ctx context.Context, _ string, record provider.Record) (bool, error) {
	name, recordType := normalizeName(record.Name), strings.ToUpper(record.Type)
	ttl := record.TTL
	if ttl <= 0 {
		ttl = defaultTTL
	}
	zoneID, records, err := c.lookup(ctx, name, recordType)
	if err != nil {
		return false, err
	}
	if len(records) == 1 && sameAddress(records[0].Content, record.Value) && (records[0].Proxied || records[0].TTL == ttl) {
		return false, nil
	}

	next := dnsRecord{Type: recordType, Name: name, Content: record.Value, TTL: ttl}
	var b batch
	for i, r := range records {
		if i == 0 {
			next.Proxied, next.Comment, next.Tags = r.Proxied, r.Comment, r.Tags
		}
		b.Deletes = append(b.Deletes, recordID{r.ID})
	}
	if next.Proxied {
		next.TTL = autoTTL
	}
	b.Posts = []dnsRecord{next}
	if err := c.applyBatch(ctx, zoneID, b); err != nil {
		return false, fmt.Errorf("cloudflare upsert %s %s: %w", recordType, name, err)
	}
	return true, nil
}

// Delete implements provider.Provider. It deletes only the record holding
// record.Value, by its ID: if that record was replaced in the meantime, the
// batch fails and nothing changes.
func (c *Client) Delete(ctx context.Context, _ string, record provider.Record) error {
	name, recordType := normalizeName(record.Name), strings.ToUpper(record.Type)
	zoneID, records, err := c.lookup(ctx, name, recordType)
	if err != nil {
		return err
	}
	for _, r := range records {
		if sameAddress(r.Content, record.Value) {
			if err := c.applyBatch(ctx, zoneID, batch{Deletes: []recordID{{r.ID}}}); err != nil {
				return fmt.Errorf("cloudflare delete %s %s %s: %w", recordType, name, record.Value, err)
			}
			return nil
		}
	}
	return provider.ErrNotFound
}
