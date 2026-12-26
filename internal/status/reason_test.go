package status_test

import (
	"slices"
	"testing"

	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/status"
)

func TestProviderReasonsAreStatusReasons(t *testing.T) {
	for _, r := range provider.Reasons {
		if !slices.Contains(status.Reasons, status.Reason(r)) {
			t.Errorf("provider reason %q has no status reason", r)
		}
	}
	if len(status.Reasons) != 9 {
		t.Errorf("%d reasons, want 9", len(status.Reasons))
	}
}
