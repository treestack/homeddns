package providers

import (
	"slices"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

// TestIncluded runs under every tag combination used in CI and checks the
// providers match the build tags.
func TestIncluded(t *testing.T) {
	got := provider.Default.List()
	if slices.Contains(got, "netcup_ccp") != netcupIncluded {
		t.Fatalf("providers = %v, netcup expected: %v", got, netcupIncluded)
	}
}
