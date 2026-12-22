package provider

import (
	"context"
	"strings"
	"testing"
)

func nopFactory(context.Context, Settings) (Provider, error) { return nil, nil }

func registryWith(names ...string) *Registry {
	registry := NewRegistry()
	for _, name := range names {
		registry.Register(name, nopFactory)
	}
	return registry
}

func TestRegisterTwicePanics(t *testing.T) {
	registry := registryWith("netcup_ccp")
	defer func() {
		recovered := recover()
		if recovered == nil || !strings.Contains(recovered.(string), "netcup_ccp") {
			t.Fatalf("expected panic naming netcup_ccp, got %v", recovered)
		}
	}()
	registry.Register("netcup_ccp", nopFactory)
}

func TestListSorted(t *testing.T) {
	got := strings.Join(registryWith("netcup_ccp", "aws_route53", "cloudflare").List(), ",")
	if got != "aws_route53,cloudflare,netcup_ccp" {
		t.Errorf("List() = %s", got)
	}
}

func TestResolve(t *testing.T) {
	tests := []struct {
		name       string
		registered []string
		configured string
		want       string
		wantErr    string
	}{
		{"case-insensitive", []string{"netcup_ccp"}, "Netcup_CCP", "netcup_ccp", ""},
		{"alias", []string{"aws_route53", "netcup_ccp"}, "route53", "aws_route53", ""},
		{"alias case-insensitive", []string{"aws_route53"}, "Route53", "aws_route53", ""},
		{"unknown lists available", []string{"aws_route53", "netcup_ccp"}, "cloudflare", "", "available in this build: aws_route53, netcup_ccp"},
		{"default netcup", []string{"aws_route53", "netcup_ccp"}, "", "netcup_ccp", ""},
		{"default single provider", []string{"aws_route53"}, "", "aws_route53", ""},
		{"no default", []string{"aws_route53", "cloudflare"}, "", "", "DNS_PROVIDER is required"},
		{"no providers", nil, "", "", "DNS_PROVIDER is required"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := registryWith(test.registered...).Resolve(test.configured)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("Resolve(%q) error = %v, want containing %q", test.configured, err, test.wantErr)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("Resolve(%q) = %q, %v; want %q", test.configured, got, err, test.want)
			}
		})
	}
}

func TestNewPassesSettings(t *testing.T) {
	registry := NewRegistry()
	var seen string
	registry.Register("fake", func(_ context.Context, settings Settings) (Provider, error) {
		seen = settings("FAKE_KEY")
		return nil, nil
	})
	_, err := registry.New(context.Background(), "fake", func(name string) string { return "value-of-" + name })
	if err != nil || seen != "value-of-FAKE_KEY" {
		t.Fatalf("settings not passed through: seen=%q err=%v", seen, err)
	}
}
