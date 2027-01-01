package provider

import (
	"net/netip"
	"strings"
)

// SameValue reports whether two record values mean the same thing. Two
// addresses are the same when they denote the same IP address, however
// they are spelled: a DNS service may return `2a01:4f8:0:0:0:0:0:10` for
// the record HomeDDNS wrote as `2a01:4f8::10`. Values that are not both
// addresses are compared without regard to case.
func SameValue(a, b string) bool {
	x, errX := netip.ParseAddr(a)
	y, errY := netip.ParseAddr(b)
	if errX == nil && errY == nil {
		return x == y
	}
	return strings.EqualFold(a, b)
}
