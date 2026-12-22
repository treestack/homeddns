package providertest

import (
	"testing"

	"github.com/treestack/homeddns/internal/provider"
)

func TestFakeContract(t *testing.T) {
	RunContract(t, func(*testing.T) provider.Provider { return NewFake() })
}
