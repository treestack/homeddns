package provider

import "testing"

func TestSameValue(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"identical IPv4", "198.51.0.10", "198.51.0.10", true},
		{"different IPv4", "198.51.0.10", "198.51.0.11", false},
		{"IPv6 expanded and compact", "2a01:4f8:0:0:0:0:0:10", "2a01:4f8::10", true},
		{"IPv6 upper and lower case", "2A01:4F8::10", "2a01:4f8::10", true},
		{"IPv6 leading zeros", "2a01:04f8:0000:0000:0000:0000:0000:0010", "2a01:4f8::10", true},
		{"different IPv6", "2a01:4f8::10", "2a01:4f8::11", false},
		{"IPv4 and IPv4-mapped IPv6", "198.51.0.10", "::ffff:198.51.0.10", false},
		{"IPv4 and IPv6", "198.51.0.10", "2a01:4f8::10", false},
		{"non-address in mixed case", "Home.Example.Com.", "home.example.com.", true},
		{"different non-addresses", "a.example.com.", "b.example.com.", false},
		{"address and non-address", "198.51.0.10", "home.example.com.", false},
		{"both empty", "", "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SameValue(test.a, test.b); got != test.want {
				t.Errorf("SameValue(%q, %q) = %v, want %v", test.a, test.b, got, test.want)
			}
			if got := SameValue(test.b, test.a); got != test.want {
				t.Errorf("SameValue(%q, %q) = %v, want %v (not symmetric)", test.b, test.a, got, test.want)
			}
		})
	}
}
