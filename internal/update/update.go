// Package update implements the DynDNS update use case independent of
// HTTP: it validates the hostname, selects the target addresses and sets
// the records through the provider.
package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/clientip"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/status"
)

// Status is a dyndns2 response word.
type Status string

// dyndns2 response words.
const (
	Good     Status = "good"
	NoChange Status = "nochg"
	NotFQDN  Status = "notfqdn"
	NoHost   Status = "nohost"
	Failure  Status = "911"
)

// DefaultTimeout limits all provider calls made for one update.
const DefaultTimeout = 30 * time.Second

// Input is one update request.
type Input struct {
	// Hostname as requested, before normalisation.
	Hostname string
	// MyIP and MyIPv6 are the explicit address parameters, "" if absent.
	MyIP   string
	MyIPv6 string
	// Client is the resolved client address, used when no explicit
	// address is given; ClientErr is set if it could not be resolved.
	Client    netip.Addr
	ClientErr error
}

// Result is the outcome of an update.
type Result struct {
	Status Status
	// Addresses are the target addresses, IPv4 first. They are set for
	// good, nochg and provider failures.
	Addresses []netip.Addr
}

// AddressList joins the addresses with commas.
func (r Result) AddressList() string {
	texts := make([]string, len(r.Addresses))
	for i, addr := range r.Addresses {
		texts[i] = addr.String()
	}
	return strings.Join(texts, ",")
}

// Service applies updates through a provider.
type Service struct {
	Provider           provider.Provider
	Domain             string
	TTL                int
	Allowlist          hostname.Allowlist
	AllowPrivateIPs    bool
	CleanupStaleRecord bool
	// Timeout limits the provider calls of one update; 0 means DefaultTimeout.
	Timeout time.Duration
	// Status, if set, records every update that reaches the provider.
	Status *status.Store
}

// Apply runs one update: hostname, allowlist, zone, addresses, records.
func (s *Service) Apply(ctx context.Context, in Input) Result {
	name := hostname.Normalize(in.Hostname)
	if err := hostname.Validate(name); err != nil {
		slog.Warn("invalid hostname", "hostname", in.Hostname, "reason", err.Error())
		return Result{Status: NotFQDN}
	}
	if !s.Allowlist.Allows(name) {
		slog.Warn("hostname not allowed", "hostname", name)
		return Result{Status: NoHost}
	}
	zone, err := hostname.Zone(name, s.Domain)
	if err != nil {
		slog.Warn("no zone for hostname", "hostname", name, "reason", err.Error())
		return Result{Status: NotFQDN}
	}
	addresses, err := SelectAddresses(in, s.AllowPrivateIPs)
	if err != nil {
		slog.Warn("address rejected", "hostname", name, "reason", err.Error())
		return Result{Status: Failure}
	}

	timeout := s.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result := Result{Status: NoChange, Addresses: addresses}
	var changed []string
	for _, addr := range addresses {
		record := provider.Record{Name: name, Type: RecordType(addr), Value: addr.String(), TTL: s.TTL}
		recordChanged, err := s.Provider.Upsert(ctx, zone, record)
		if err != nil {
			attrs := []any{"hostname", name, "type", record.Type, "address", record.Value, "error", err.Error()}
			if len(changed) > 0 {
				attrs = append(attrs, "changed", strings.Join(changed, ","))
				slog.Error("partial update: record failed after others were changed", attrs...)
			} else {
				slog.Error("update failed", attrs...)
			}
			s.record(name, Failure, addresses)
			return Result{Status: Failure, Addresses: addresses}
		}
		if recordChanged {
			changed = append(changed, record.Type+" "+record.Value)
			result.Status = Good
		}
	}

	if result.Status == Good {
		slog.Info("updated", "hostname", name, "addresses", result.AddressList())
	} else {
		slog.Info("no change needed", "hostname", name, "addresses", result.AddressList())
	}
	s.record(name, result.Status, addresses)

	if s.CleanupStaleRecord && len(addresses) == 1 {
		s.cleanup(ctx, zone, name, otherType(RecordType(addresses[0])))
	}
	return result
}

func (s *Service) record(name string, result Status, addresses []netip.Addr) {
	if s.Status != nil {
		s.Status.Record(name, string(result), addresses)
	}
}

// cleanup deletes the record of the other address family if it exists.
// Failures are only logged.
func (s *Service) cleanup(ctx context.Context, zone, name, staleType string) {
	stale, err := s.Provider.Get(ctx, zone, name, staleType)
	if errors.Is(err, provider.ErrNotFound) {
		return
	}
	if err != nil {
		slog.Warn("cannot check for stale record", "hostname", name, "type", staleType, "error", err.Error())
		return
	}
	err = s.Provider.Delete(ctx, zone, stale)
	switch {
	case errors.Is(err, provider.ErrNotFound):
		slog.Info("stale record changed meanwhile, not deleted", "hostname", name, "type", staleType)
	case err != nil:
		slog.Warn("cannot delete stale record", "hostname", name, "type", staleType, "error", err.Error())
	default:
		slog.Info("deleted stale record", "hostname", name, "type", staleType, "address", stale.Value)
	}
}

// SelectAddresses returns the target addresses of an update, IPv4 first:
// the explicit myip/myipv6 values, otherwise the client address. Unless
// allowPrivate is set, every address must be a public DynDNS target.
func SelectAddresses(in Input, allowPrivate bool) ([]netip.Addr, error) {
	var ipv4, ipv6 netip.Addr
	for _, param := range []struct{ name, value string }{{"myip", in.MyIP}, {"myipv6", in.MyIPv6}} {
		if strings.TrimSpace(param.value) == "" {
			continue
		}
		addr, err := clientip.ParseAddr(param.value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", param.name, err)
		}
		if param.name == "myipv6" && addr.Is4() {
			return nil, fmt.Errorf("myipv6: %s is not an IPv6 address", addr)
		}
		target := &ipv6
		if addr.Is4() {
			target = &ipv4
		}
		if target.IsValid() {
			return nil, fmt.Errorf("%s: more than one address of the same family", param.name)
		}
		*target = addr
	}

	if !ipv4.IsValid() && !ipv6.IsValid() {
		if in.ClientErr != nil {
			return nil, fmt.Errorf("client address: %w", in.ClientErr)
		}
		client := in.Client.Unmap()
		if !client.IsValid() {
			return nil, errors.New("no address given and client address unknown")
		}
		if client.Is4() {
			ipv4 = client
		} else {
			ipv6 = client
		}
	}

	var addresses []netip.Addr
	for _, addr := range []netip.Addr{ipv4, ipv6} {
		if !addr.IsValid() {
			continue
		}
		if !allowPrivate {
			if reason := clientip.NonPublicReason(addr); reason != "" {
				return nil, fmt.Errorf("%s is not a public address (%s); set ALLOW_PRIVATE_IPS=true to allow", addr, reason)
			}
		}
		addresses = append(addresses, addr)
	}
	return addresses, nil
}

// RecordType returns "A" for IPv4 and "AAAA" for IPv6 addresses.
func RecordType(addr netip.Addr) string {
	if addr.Unmap().Is4() {
		return "A"
	}
	return "AAAA"
}

func otherType(recordType string) string {
	if recordType == "A" {
		return "AAAA"
	}
	return "A"
}
