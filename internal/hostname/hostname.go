// Package hostname normalises and validates the hostnames clients ask to
// update, finds the DNS zone they belong to and applies the allowlist.
package hostname

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/net/publicsuffix"
)

const (
	maxNameLength  = 253
	maxLabelLength = 63
)

// Normalize lower-cases a requested hostname, decodes a URL-encoded "*"
// and removes one trailing dot.
func Normalize(raw string) string {
	name := strings.ToLower(strings.TrimSpace(raw))
	name = strings.ReplaceAll(name, "%2a", "*")
	return strings.TrimSuffix(name, ".")
}

// Validate checks that name is a fully qualified hostname that can hold
// address records: at least two labels of letters, digits and hyphens
// (not at the start or end), at most 63 characters per label and 253 in
// total, with "*" allowed only as the complete first label.
func Validate(name string) error {
	if name == "" {
		return errors.New("hostname is empty")
	}
	if len(name) > maxNameLength {
		return fmt.Errorf("hostname is longer than %d characters", maxNameLength)
	}
	labels := strings.Split(name, ".")
	if len(labels) < 2 {
		return fmt.Errorf("hostname %q is not fully qualified", name)
	}
	for i, label := range labels {
		if label == "*" && i == 0 {
			continue
		}
		if err := validateLabel(label); err != nil {
			return fmt.Errorf("hostname %q: %w", name, err)
		}
	}
	return nil
}

func validateLabel(label string) error {
	if label == "" {
		return errors.New("empty label")
	}
	if len(label) > maxLabelLength {
		return fmt.Errorf("label %q is longer than %d characters", label, maxLabelLength)
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return fmt.Errorf("label %q starts or ends with a hyphen", label)
	}
	for _, c := range label {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return fmt.Errorf("label %q contains %q", label, c)
		}
	}
	return nil
}

// Zone returns the DNS zone of a normalised hostname: domain if the
// hostname equals it or lies below it, otherwise the registrable domain
// according to the Public Suffix List. A hostname that is itself a public
// suffix has no zone.
func Zone(name, domain string) (string, error) {
	if domain != "" && (name == domain || strings.HasSuffix(name, "."+domain)) {
		return domain, nil
	}
	zone, err := publicsuffix.EffectiveTLDPlusOne(name)
	if err != nil {
		return "", fmt.Errorf("no zone for %q: %w", name, err)
	}
	return zone, nil
}

// Relative returns name relative to zone: "@" for the zone apex, otherwise
// the labels in front of the zone ("home", "*", "a.b"). A name outside the
// zone is returned unchanged.
func Relative(name, zone string) string {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	zone = strings.ToLower(strings.TrimSuffix(zone, "."))
	if name == zone {
		return "@"
	}
	if prefix, ok := strings.CutSuffix(name, "."+zone); ok {
		return prefix
	}
	return name
}
