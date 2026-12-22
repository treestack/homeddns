package hostname

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := map[string]string{
		"Home.Example.COM.":  "home.example.com",
		"home.example.com":   "home.example.com",
		"%2A.example.com":    "*.example.com",
		"%2a.example.com":    "*.example.com",
		"  home.example.com": "home.example.com",
	}
	for raw, want := range tests {
		if got := Normalize(raw); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	long := strings.Repeat("a", 63)
	tests := []struct {
		name  string
		valid bool
	}{
		{"home.example.com", true},
		{"*.example.com", true},
		{"example.com", true},
		{"a-b.example.com", true},
		{"xn--bcher-kva.example", true},
		{long + ".example.com", true},
		{"", false},
		{"home", false},
		{"ho_me.example.com", false},
		{"a.*.example.com", false},
		{"*a.example.com", false},
		{"-home.example.com", false},
		{"home-.example.com", false},
		{"home..example.com", false},
		{".example.com", false},
		{long + "a.example.com", false},
		{strings.Repeat(long+".", 4) + "com", false}, // 260 characters
		{"ho me.example.com", false},
	}
	for _, test := range tests {
		err := Validate(test.name)
		if (err == nil) != test.valid {
			t.Errorf("Validate(%q) = %v, want valid=%v", test.name, err, test.valid)
		}
	}
}

func TestZone(t *testing.T) {
	tests := []struct {
		name, domain, zone, relative string
		wantErr                      bool
	}{
		{"home.dyn.example.com", "dyn.example.com", "dyn.example.com", "home", false},
		{"dyn.example.com", "dyn.example.com", "dyn.example.com", "@", false},
		{"home.other.org", "dyn.example.com", "other.org", "home", false},
		{"home.example.co.uk", "", "example.co.uk", "home", false},
		{"a.b.example.com", "", "example.com", "a.b", false},
		{"*.example.com", "", "example.com", "*", false},
		{"example.com", "", "example.com", "@", false},
		{"co.uk", "", "", "", true},
		{"com", "", "", "", true},
	}
	for _, test := range tests {
		zone, err := Zone(test.name, test.domain)
		if test.wantErr {
			if err == nil {
				t.Errorf("Zone(%q) = %q, want error", test.name, zone)
			}
			continue
		}
		if err != nil || zone != test.zone {
			t.Errorf("Zone(%q, %q) = %q, %v; want %q", test.name, test.domain, zone, err, test.zone)
			continue
		}
		if relative := Relative(test.name, zone); relative != test.relative {
			t.Errorf("Relative(%q, %q) = %q, want %q", test.name, zone, relative, test.relative)
		}
	}
}

func TestRelativeOutsideZone(t *testing.T) {
	if got := Relative("home.other.org", "example.com"); got != "home.other.org" {
		t.Errorf("Relative outside zone = %q", got)
	}
	if got := Relative("Home.Example.com.", "example.com"); got != "home" {
		t.Errorf("Relative mixed case = %q", got)
	}
}

func TestAllowlist(t *testing.T) {
	tests := []struct {
		list, name string
		allowed    bool
	}{
		{"home.example.com", "home.example.com", true},
		{"home.example.com", "nas.example.com", false},
		{" Home.Example.com. ", "home.example.com", true},
		{"*.dyn.example.com", "a.b.dyn.example.com", true},
		{"*.dyn.example.com", "home.dyn.example.com", true},
		{"*.dyn.example.com", "dyn.example.com", false},
		{"*.dyn.example.com", "*.dyn.example.com", true},
		{"*.dyn.example.com", "xdyn.example.com", false},
		{"home.example.com,,*.dyn.example.com", "x.dyn.example.com", true},
		{"", "anything.example.org", true},
		{" , ", "anything.example.org", true},
	}
	for _, test := range tests {
		if got := ParseAllowlist(test.list).Allows(test.name); got != test.allowed {
			t.Errorf("allowlist %q allows %q = %v, want %v", test.list, test.name, got, test.allowed)
		}
	}
}
