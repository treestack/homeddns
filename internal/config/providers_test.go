package config_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/provider"
	_ "github.com/treestack/homeddns/internal/provider/cloudflare"
	_ "github.com/treestack/homeddns/internal/provider/netcup"
)

func secretFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func settingsFrom(vars map[string]string) provider.Settings {
	return config.NewSettings(nil, func(name string) string { return vars[name] })
}

func TestNetcupCredentialsFromFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir()) // no ~/.homeddns/netcup_credentials
	vars := map[string]string{
		"NETCUP_CUSTOMER_NUMBER_FILE": secretFile(t, "12345"),
		"NETCUP_API_KEY_FILE":         secretFile(t, "key"),
		"NETCUP_API_PASSWORD_FILE":    secretFile(t, "password"),
	}
	p, err := provider.Default.New(context.Background(), "netcup_ccp", settingsFrom(vars))
	if err != nil {
		t.Fatal(err)
	}
	_ = p.Close(context.Background())

	delete(vars, "NETCUP_API_PASSWORD_FILE")
	if _, err := provider.Default.New(context.Background(), "netcup_ccp", settingsFrom(vars)); err == nil {
		t.Error("want an error when a credential is missing")
	}
}

func TestCloudflareTokenFromFile(t *testing.T) {
	vars := map[string]string{"CLOUDFLARE_API_TOKEN_FILE": secretFile(t, "token")}
	p, err := provider.Default.New(context.Background(), "cloudflare", settingsFrom(vars))
	if err != nil {
		t.Fatal(err)
	}
	_ = p.Close(context.Background())
	if _, err := provider.Default.New(context.Background(), "cloudflare", settingsFrom(nil)); err == nil {
		t.Error("want an error without a token")
	}
}
