//go:build !single_provider || netcup_ccp

package main

import _ "github.com/treestack/homeddns/internal/provider/netcup" // registers netcup_ccp
