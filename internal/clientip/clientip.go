// Package clientip parses update addresses, decides whether they can be
// public DynDNS targets and resolves the address of the requesting client,
// honouring X-Forwarded-For only from trusted proxies.
package clientip

import (
	"fmt"
	"net/http"
	"net/netip"
	"strings"
)

// ParseAddr parses an address as sent in myip/myipv6. Surrounding
// whitespace and square brackets are accepted, IPv4-mapped IPv6 addresses
// become IPv4, and addresses with a zone identifier are rejected.
func ParseAddr(value string) (netip.Addr, error) {
	text := strings.TrimSpace(value)
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = text[1 : len(text)-1]
	}
	addr, err := netip.ParseAddr(text)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("invalid IP address %q", value)
	}
	if addr.Zone() != "" {
		return netip.Addr{}, fmt.Errorf("IP address %q must not have a zone identifier", value)
	}
	return addr.Unmap(), nil
}

// parseHostPort parses an address that may carry a port, as in RemoteAddr
// or X-Forwarded-For entries ("198.51.0.10:4711", "[2a01:4f8::10]:443").
func parseHostPort(value string) (netip.Addr, error) {
	text := strings.TrimSpace(value)
	if addrPort, err := netip.ParseAddrPort(text); err == nil {
		return ParseAddr(addrPort.Addr().WithZone("").String())
	}
	return ParseAddr(text)
}

// ParsePrefixes parses a comma-separated list of CIDR prefixes and single
// addresses, as in TRUSTED_PROXIES. Empty entries are ignored.
func ParsePrefixes(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for _, entry := range strings.Split(list, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.Contains(entry, "/") {
			prefix, err := netip.ParsePrefix(entry)
			if err != nil {
				return nil, fmt.Errorf("invalid prefix %q", entry)
			}
			if prefix.Addr().Is4In6() && prefix.Bits() >= 96 {
				prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
			}
			prefixes = append(prefixes, prefix.Masked())
			continue
		}
		addr, err := ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("invalid address %q", entry)
		}
		prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return prefixes, nil
}

// nonPublicRanges are ranges not covered by the netip helpers that cannot
// be DynDNS targets either.
var nonPublicRanges = []struct {
	prefix netip.Prefix
	reason string
}{
	{netip.MustParsePrefix("100.64.0.0/10"), "carrier-grade NAT address (RFC 6598)"},
	{netip.MustParsePrefix("192.0.2.0/24"), "documentation address (RFC 5737)"},
	{netip.MustParsePrefix("198.51.100.0/24"), "documentation address (RFC 5737)"},
	{netip.MustParsePrefix("203.0.113.0/24"), "documentation address (RFC 5737)"},
	{netip.MustParsePrefix("2001:db8::/32"), "documentation address (RFC 3849)"},
	{netip.MustParsePrefix("3fff::/20"), "documentation address (RFC 9637)"},
}

// NonPublicReason returns why addr cannot be a public DynDNS target, or ""
// if it can.
func NonPublicReason(addr netip.Addr) string {
	addr = addr.Unmap()
	switch {
	case !addr.IsValid():
		return "invalid address"
	case addr.IsUnspecified():
		return "unspecified address"
	case addr.IsLoopback():
		return "loopback address"
	case addr.IsMulticast():
		return "multicast address"
	case addr.IsLinkLocalUnicast():
		return "link-local address"
	case addr.IsPrivate():
		return "private address"
	}
	for _, r := range nonPublicRanges {
		if r.prefix.Contains(addr) {
			return r.reason
		}
	}
	return ""
}

// Resolver determines the address of the client that sent a request.
type Resolver struct {
	// Trusted lists the proxies whose X-Forwarded-For header is honoured.
	Trusted []netip.Prefix
}

// Resolve returns the client address of req. It is the TCP peer, unless
// the peer is a trusted proxy: then the X-Forwarded-For entries of all
// headers are read from right to left and the first one that is not a
// trusted proxy is the client. If all entries are trusted, the leftmost
// is used; if there are none, the peer.
func (r Resolver) Resolve(req *http.Request) (netip.Addr, error) {
	peer, err := parseHostPort(req.RemoteAddr)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("peer address: %w", err)
	}
	if !r.trusted(peer) {
		return peer, nil
	}

	var entries []string
	for _, header := range req.Header.Values("X-Forwarded-For") {
		entries = append(entries, strings.Split(header, ",")...)
	}
	client := peer
	for i := len(entries) - 1; i >= 0; i-- {
		client, err = parseHostPort(entries[i])
		if err != nil {
			return netip.Addr{}, fmt.Errorf("X-Forwarded-For entry: %w", err)
		}
		if !r.trusted(client) {
			return client, nil
		}
	}
	return client, nil
}

// PeerTrusted reports whether the TCP peer of req is a trusted proxy.
// X-Forwarded-For is not consulted.
func (r Resolver) PeerTrusted(req *http.Request) bool {
	peer, err := parseHostPort(req.RemoteAddr)
	return err == nil && r.trusted(peer)
}

func (r Resolver) trusted(addr netip.Addr) bool {
	for _, prefix := range r.Trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}
