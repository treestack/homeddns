package main

import (
	"slices"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

// TestProvidersInBuild runs under every tag combination of mise run
// test:tags and checks that the providers match the build tags.
func TestProvidersInBuild(t *testing.T) {
	got := provider.Default.List()
	if slices.Contains(got, "netcup_ccp") != netcupIncluded {
		t.Fatalf("providers = %v, netcup expected: %v", got, netcupIncluded)
	}
}
