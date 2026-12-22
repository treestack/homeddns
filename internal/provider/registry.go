package provider

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// DefaultName is the provider used when none is configured and it is part
// of the build.
const DefaultName = "netcup_ccp"

// aliases maps alternative names to registered provider names.
var aliases = map[string]string{
	"route53": "aws_route53",
}

// Registry holds the provider factories available in this build.
type Registry struct {
	factories map[string]Factory
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{factories: map[string]Factory{}}
}

// Register makes a provider available under name. Registering a name
// twice is a programming error and panics, which fails startup.
func (r *Registry) Register(name string, factory Factory) {
	if _, taken := r.factories[name]; taken {
		panic(fmt.Sprintf("provider %q registered twice", name))
	}
	r.factories[name] = factory
}

// List returns the registered provider names in alphabetical order.
func (r *Registry) List() []string {
	return slices.Sorted(maps.Keys(r.factories))
}

// Resolve returns the registered name for a configured provider name. The
// name is compared case-insensitively and aliases are applied. An empty
// name selects the default provider.
func (r *Registry) Resolve(configured string) (string, error) {
	available := strings.Join(r.List(), ", ")
	name := strings.ToLower(strings.TrimSpace(configured))
	if name == "" {
		if _, ok := r.factories[DefaultName]; ok {
			return DefaultName, nil
		}
		if len(r.factories) == 1 {
			return r.List()[0], nil
		}
		return "", fmt.Errorf("DNS_PROVIDER is required (available: %s)", available)
	}
	if target, ok := aliases[name]; ok {
		name = target
	}
	if _, ok := r.factories[name]; !ok {
		return "", fmt.Errorf("unknown DNS_PROVIDER %q (available in this build: %s)", configured, available)
	}
	return name, nil
}

// New creates the provider registered under name (as returned by Resolve).
func (r *Registry) New(ctx context.Context, name string, settings Settings) (Provider, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("unknown provider %q", name)
	}
	created, err := factory(ctx, settings)
	if err != nil {
		return nil, fmt.Errorf("create provider %s: %w", name, err)
	}
	return created, nil
}

// Default is the registry providers add themselves to from init.
var Default = NewRegistry()

// Register adds a provider to the default registry.
func Register(name string, factory Factory) { Default.Register(name, factory) }
