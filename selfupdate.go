package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/hostname"
	"github.com/treestack/homeddns/internal/provider"
)

// selfUpdateTimeout limits the whole update command.
const selfUpdateTimeout = 30 * time.Second

// publicIPServices answer with the caller's public address as plain text.
// api.ipify.org only answers over IPv4, api6.ipify.org only over IPv6, so
// each returns the address of the requested family. Replaced in tests.
var publicIPServices = map[string]string{
	"A":    "https://api.ipify.org",
	"AAAA": "https://api6.ipify.org",
}

// selfUpdate sets the record of the requested type for name to this
// machine's public address, using DOMAIN as the zone.
func selfUpdate(ctx context.Context, registry *provider.Registry, cfg *config.Config, name, recordType string) error {
	if cfg.Domain == "" {
		return errors.New("DOMAIN is required for the update command")
	}
	name = hostname.Normalize(name)
	if err := hostname.Validate(name); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, selfUpdateTimeout)
	defer cancel()

	addr, err := publicAddress(ctx, recordType)
	if err != nil {
		return fmt.Errorf("determine public address: %w", err)
	}

	p, err := registry.New(ctx, cfg.Provider, cfg.Settings)
	if err != nil {
		return err
	}
	defer p.Close(context.WithoutCancel(ctx))

	changed, err := p.Upsert(ctx, cfg.Domain, provider.Record{Name: name, Type: recordType, Value: addr.String(), TTL: cfg.TTL})
	if err != nil {
		return fmt.Errorf("update %s record of %s: %w", recordType, name, err)
	}
	if changed {
		slog.Info("updated", "hostname", name, "type", recordType, "address", addr.String())
	} else {
		slog.Info("no change needed", "hostname", name, "type", recordType, "address", addr.String())
	}
	return nil
}

// publicAddress asks the lookup service for this machine's public address
// of the family of recordType.
func publicAddress(ctx context.Context, recordType string) (netip.Addr, error) {
	url, ok := publicIPServices[recordType]
	if !ok {
		return netip.Addr{}, fmt.Errorf("unsupported record type %q", recordType)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return netip.Addr{}, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return netip.Addr{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return netip.Addr{}, fmt.Errorf("%s answered with HTTP status %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 256))
	if err != nil {
		return netip.Addr{}, err
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if err != nil || addr.Zone() != "" {
		return netip.Addr{}, fmt.Errorf("%s did not answer with an address", url)
	}
	addr = addr.Unmap()
	if (recordType == "A") != addr.Is4() {
		return netip.Addr{}, fmt.Errorf("%s returned %s, which is not a %s address", url, addr, recordType)
	}
	return addr, nil
}
