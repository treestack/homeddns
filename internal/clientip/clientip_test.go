package clientip

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestParseAddr(t *testing.T) {
	tests := []struct {
		value, want string
		wantErr     bool
	}{
		{"198.51.0.10", "198.51.0.10", false},
		{"  198.51.0.10 ", "198.51.0.10", false},
		{"2a01:4f8::10", "2a01:4f8::10", false},
		{"[2a01:4f8::10]", "2a01:4f8::10", false},
		{"::ffff:198.51.0.10", "198.51.0.10", false},
		{"fe80::1%eth0", "", true},
		{"not-an-ip", "", true},
		{"198.51.0.10:80", "", true},
		{"", "", true},
	}
	for _, test := range tests {
		got, err := ParseAddr(test.value)
		if test.wantErr {
			if err == nil {
				t.Errorf("ParseAddr(%q) = %v, want error", test.value, got)
			}
			continue
		}
		if err != nil || got.String() != test.want {
			t.Errorf("ParseAddr(%q) = %v, %v; want %s", test.value, got, err, test.want)
		}
	}
}

func TestParsePrefixes(t *testing.T) {
	got, err := ParsePrefixes(" 10.0.0.0/8, fd00::/8,198.51.0.10 ,, 2a01:4f8::1, 10.1.2.3/16")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"10.0.0.0/8", "fd00::/8", "198.51.0.10/32", "2a01:4f8::1/128", "10.1.0.0/16"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("prefix %d = %s, want %s", i, got[i], want[i])
		}
	}

	_, err = ParsePrefixes("10.0.0.0/8,not-an-ip")
	if err == nil || !strings.Contains(err.Error(), "not-an-ip") {
		t.Errorf("invalid entry error = %v, want naming not-an-ip", err)
	}
	if _, err = ParsePrefixes("10.0.0.0/33"); err == nil {
		t.Error("invalid prefix accepted")
	}
}

func TestNonPublicReason(t *testing.T) {
	tests := []struct {
		addr   string
		public bool
	}{
		{"198.51.0.10", true},
		{"93.184.216.34", true},
		{"2a01:4f8::10", true},
		{"127.0.0.1", false},
		{"::1", false},
		{"0.0.0.0", false},
		{"::", false},
		{"224.0.0.1", false},
		{"ff02::1", false},
		{"169.254.1.1", false},
		{"fe80::1", false},
		{"10.1.2.3", false},
		{"172.16.0.1", false},
		{"192.168.1.10", false},
		{"fd00::1", false},
		{"100.64.1.2", false},
		{"192.0.2.1", false},
		{"198.51.100.1", false},
		{"203.0.113.1", false},
		{"2001:db8::1", false},
		{"3fff::1", false},
		{"::ffff:10.0.0.1", false},
	}
	for _, test := range tests {
		reason := NonPublicReason(netip.MustParseAddr(test.addr))
		if (reason == "") != test.public {
			t.Errorf("NonPublicReason(%s) = %q, want public=%v", test.addr, reason, test.public)
		}
	}
}

func TestPeerTrusted(t *testing.T) {
	trusted, _ := ParsePrefixes("10.0.0.0/8")
	resolver := Resolver{Trusted: trusted}
	tests := []struct {
		name      string
		remote    string
		forwarded string
		want      bool
	}{
		{"trusted peer", "10.0.0.2:4711", "", true},
		{"untrusted peer", "203.0.0.5:4711", "", false},
		{"untrusted peer forwarding a trusted address", "203.0.0.5:4711", "10.0.0.2", false},
		{"unparsable peer", "garbage", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/status", nil)
			req.RemoteAddr = test.remote
			if test.forwarded != "" {
				req.Header.Set("X-Forwarded-For", test.forwarded)
			}
			if got := resolver.PeerTrusted(req); got != test.want {
				t.Fatalf("PeerTrusted = %v, want %v", got, test.want)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	trusted, _ := ParsePrefixes("10.0.0.0/8,fd00::/8")
	tests := []struct {
		name    string
		trusted bool
		remote  string
		headers []string
		want    string
		wantErr bool
	}{
		{"no proxies, header ignored", false, "198.51.0.10:4711", []string{"203.0.0.5"}, "198.51.0.10", false},
		{"untrusted peer spoofing", true, "198.51.0.10:4711", []string{"203.0.0.5"}, "198.51.0.10", false},
		{"ipv6 peer", false, "[2a01:4f8::10]:443", nil, "2a01:4f8::10", false},
		{"ingress chain", true, "10.0.0.2:4711", []string{"203.0.0.5, 198.51.0.10"}, "198.51.0.10", false},
		{"skips trusted hops", true, "10.0.0.2:4711", []string{"203.0.0.5, 198.51.0.10, 10.0.0.9"}, "198.51.0.10", false},
		{"multiple headers", true, "10.0.0.2:4711", []string{"203.0.0.5", "198.51.0.10, 10.0.0.9"}, "198.51.0.10", false},
		{"entries with ports", true, "[fd00::2]:4711", []string{"[2a01:4f8::10]:5555"}, "2a01:4f8::10", false},
		{"all trusted uses leftmost", true, "10.0.0.2:4711", []string{"10.0.0.7, 10.0.0.9"}, "10.0.0.7", false},
		{"trusted without header", true, "10.0.0.2:4711", nil, "10.0.0.2", false},
		{"invalid entry", true, "10.0.0.2:4711", []string{"garbage"}, "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resolver := Resolver{}
			if test.trusted {
				resolver.Trusted = trusted
			}
			req := httptest.NewRequest("GET", "/nic/update", nil)
			req.RemoteAddr = test.remote
			for _, header := range test.headers {
				req.Header.Add("X-Forwarded-For", header)
			}
			got, err := resolver.Resolve(req)
			if test.wantErr {
				if err == nil {
					t.Fatalf("Resolve = %v, want error", got)
				}
				return
			}
			if err != nil || got.String() != test.want {
				t.Fatalf("Resolve = %v, %v; want %s", got, err, test.want)
			}
		})
	}
}
