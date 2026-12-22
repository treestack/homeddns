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
	if slices.Contains(got, "aws_route53") != route53Included {
		t.Fatalf("providers = %v, route53 expected: %v", got, route53Included)
	}
}
