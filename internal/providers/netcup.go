//go:build !single_provider || netcup_ccp

package providers

import _ "github.com/treestack/homeddns/internal/provider/netcup" // registers netcup_ccp
