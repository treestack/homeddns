package hostname

import "strings"

// Allowlist restricts which hostnames may be updated. Entries are exact
// hostnames or "*.suffix" patterns. An empty allowlist allows everything.
type Allowlist []string

// ParseAllowlist parses a comma-separated ALLOWED_HOSTNAMES value. Entries
// are trimmed, lower-cased and stripped of one trailing dot; empty entries
// are ignored.
func ParseAllowlist(value string) Allowlist {
	var list Allowlist
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(entry)), ".")
		if entry != "" {
			list = append(list, entry)
		}
	}
	return list
}

// Allows reports whether a normalised hostname may be updated. A "*.suffix"
// entry matches every name below suffix at any depth, including the
// literal wildcard name, but not suffix itself.
func (a Allowlist) Allows(name string) bool {
	if len(a) == 0 {
		return true
	}
	for _, entry := range a {
		if suffix, isPattern := strings.CutPrefix(entry, "*."); isPattern {
			if strings.HasSuffix(name, "."+suffix) {
				return true
			}
		} else if name == entry {
			return true
		}
	}
	return false
}
