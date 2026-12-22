// Package provider defines the contract between the DynDNS core and DNS
// providers, and the registry through which providers plug in.
//
// A provider lives in its own package and registers a Factory from its
// init function. Which providers are part of a binary is decided at build
// time by the provider_<name>.go files of package main, which import
// their packages under build tags.
package provider

import (
	"context"
	"errors"
)

// ErrNotFound reports that no record with the requested name, type (and,
// for Delete, value) exists.
var ErrNotFound = errors.New("record not found")

// Record is one address record. Name is the fully qualified hostname,
// lower case and without a trailing dot; Type is "A" or "AAAA". A TTL of
// zero means unknown or not managed by the provider.
type Record struct {
	Name  string
	Type  string
	Value string
	TTL   int
}

// Provider changes records at a DNS service. Every method gets the zone
// the core determined for the hostname; providers that discover zones on
// their own may ignore it.
type Provider interface {
	// Name returns the name the provider is registered under.
	Name() string
	// Get returns the record with the given name and type, or ErrNotFound.
	Get(ctx context.Context, zone, name, recordType string) (Record, error)
	// Upsert creates or replaces the record. If the record already has
	// the requested value it sends nothing and reports changed=false.
	Upsert(ctx context.Context, zone string, record Record) (changed bool, err error)
	// Delete removes the record only if it still holds record.Value;
	// otherwise it changes nothing and returns ErrNotFound.
	Delete(ctx context.Context, zone string, record Record) error
	// Close releases sessions and other resources.
	Close(ctx context.Context) error
}

// Settings returns the value of the setting with the given name (for
// example "NETCUP_API_KEY"), or "" if it is not set. Providers read their
// settings only through it.
type Settings func(name string) string

// Factory creates a provider from its settings.
type Factory func(ctx context.Context, settings Settings) (Provider, error)
