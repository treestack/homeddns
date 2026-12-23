package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/logging"
)

func hashFor(t *testing.T, password string, cost int) string {
	t.Helper()
	hash, err := auth.HashPassword(password, cost)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func writeClientsFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clients.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// loadClients loads the configuration from vars and runs RequireCredentials.
func loadClients(t *testing.T, vars map[string]string) (*Config, error) {
	t.Helper()
	all := map[string]string{"AUTH_USERNAME": "", "AUTH_PASSWORD": ""}
	for k, v := range vars {
		all[k] = v
	}
	config, err := Load(testRegistry(), env(all))
	if err != nil {
		t.Fatal(err)
	}
	return config, config.RequireCredentials()
}

func TestClientsFile(t *testing.T) {
	captureLogs(t)
	hash := hashFor(t, "s3cret", bcrypt.MinCost)
	path := writeClientsFile(t, `
# routers
[clients.home]
password_hash = "`+hash+`"
hostnames = ["home.example.com"]

[clients.office]
password_hash = "`+hash+`"
hostnames = ["Office.Example.com.", "*.lab.example.com"]
`)
	config, err := loadClients(t, map[string]string{"CLIENTS_FILE": path})
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Clients) != 2 || config.Clients[0].Name != "home" || config.Clients[1].Name != "office" {
		t.Fatalf("clients = %+v", config.Clients)
	}
	office := config.Clients[1]
	if !office.Hashed() || !office.Allowlist.Allows("office.example.com") || !office.Allowlist.Allows("a.lab.example.com") ||
		office.Allowlist.Allows("home.example.com") {
		t.Fatalf("office = %+v", office)
	}
}

func TestClientsFileErrors(t *testing.T) {
	captureLogs(t)
	hash := hashFor(t, "s3cret", bcrypt.MinCost)
	tests := []struct {
		name, content, want string
	}{
		{"invalid TOML", "[clients.home\n", "toml: line "},
		{"unknown key", "[clients.home]\npassword_hash = \"" + hash + "\"\nhostname = [\"home.example.com\"]\n", `client "home": unknown key "hostname"`},
		{"unknown top-level key", "port = 1\n", `unknown key "port"`},
		{"missing hash", "[clients.home]\nhostnames = [\"home.example.com\"]\n", "password_hash is missing"},
		{"plain password", "[clients.home]\npassword_hash = \"s3cret\"\nhostnames = [\"home.example.com\"]\n", "not a bcrypt hash"},
		{"no hostnames", "[clients.home]\npassword_hash = \"" + hash + "\"\nhostnames = []\n", "hostnames must not be empty"},
		{"duplicate table", "[clients.home]\npassword_hash = \"" + hash + "\"\nhostnames = [\"a.example.com\"]\n[clients.home]\n", "home"},
		{"colon in name", "[clients.\"a:b\"]\npassword_hash = \"" + hash + "\"\nhostnames = [\"a.example.com\"]\n", "colons"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeClientsFile(t, test.content)
			_, err := loadClients(t, map[string]string{"CLIENTS_FILE": path})
			if err == nil || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), path) {
				t.Fatalf("err = %v, want one naming %q and the file", err, test.want)
			}
		})
	}

	_, err := loadClients(t, map[string]string{"CLIENTS_FILE": filepath.Join(t.TempDir(), "missing.toml")})
	if err == nil || !strings.Contains(err.Error(), "missing.toml") {
		t.Fatalf("missing file: err = %v", err)
	}
}

func TestDuplicateClientAcrossSources(t *testing.T) {
	captureLogs(t)
	path := writeClientsFile(t, "[clients.home]\npassword_hash = \""+hashFor(t, "x", bcrypt.MinCost)+"\"\nhostnames = [\"home.example.com\"]\n")
	_, err := loadClients(t, map[string]string{"CLIENTS_FILE": path, "AUTH_USERNAME": "home", "AUTH_PASSWORD": "pw"})
	if err == nil || !strings.Contains(err.Error(), `"home"`) {
		t.Fatalf("err = %v, want the duplicate client named", err)
	}
}

func TestWeakHashWarning(t *testing.T) {
	logs := captureLogs(t)
	path := writeClientsFile(t, "[clients.home]\npassword_hash = \""+hashFor(t, "x", bcrypt.MinCost)+"\"\nhostnames = [\"home.example.com\"]\n")
	if _, err := loadClients(t, map[string]string{"CLIENTS_FILE": path}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "weak password hash") || !strings.Contains(logs.String(), "user=home") {
		t.Fatalf("no warning about the weak hash:\n%s", logs)
	}
}

func TestOptionClients(t *testing.T) {
	logs := captureLogs(t)
	logging.SetLevel("debug")
	path := writeOptions(t, `{"log_level": "debug", "clients": [
		{"name": "office", "password": "opt-secret-1", "hostnames": "office.example.com, *.lab.example.com"},
		{"name": "garage", "password": "opt-secret-2", "hostnames": "garage.example.com"}]}`)
	config, err := loadClients(t, map[string]string{"ADDON_OPTIONS_PATH": path})
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Clients) != 2 || config.Clients[0].Name != "office" || config.Clients[0].Hashed() ||
		!config.Clients[0].Allowlist.Allows("x.lab.example.com") || config.Clients[1].Name != "garage" {
		t.Fatalf("clients = %+v", config.Clients)
	}
	if strings.Contains(logs.String(), "opt-secret") {
		t.Fatalf("client password in the log:\n%s", logs)
	}
}

func TestOptionClientErrors(t *testing.T) {
	captureLogs(t)
	for _, test := range []struct{ clients, want string }{
		{`[{"name": "", "password": "pw", "hostnames": "a.example.com"}]`, "no name"},
		{`[{"name": "a", "password": "", "hostnames": "a.example.com"}]`, "no password"},
		{`[{"name": "a", "password": "pw", "hostnames": ""}]`, "hostnames must not be empty"},
		{`[{"name": "a", "password": "pw", "hostnames": "a.example.com", "extra": 1}]`, "extra"},
		{`[{"name": "a", "password": "pw", "hostnames": "a.example.com"}, {"name": "a", "password": "pw", "hostnames": "b.example.com"}]`, "defined twice"},
	} {
		path := writeOptions(t, `{"clients": `+test.clients+`}`)
		if _, err := loadClients(t, map[string]string{"ADDON_OPTIONS_PATH": path}); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: err = %v, want %q", test.clients, err, test.want)
		}
	}
}

func TestClientsOnly(t *testing.T) {
	captureLogs(t)
	path := writeClientsFile(t, "[clients.home]\npassword_hash = \""+hashFor(t, "x", bcrypt.MinCost)+"\"\nhostnames = [\"home.example.com\"]\n")
	if _, err := loadClients(t, map[string]string{"CLIENTS_FILE": path}); err != nil {
		t.Fatalf("server without AUTH_* but with a clients file: %v", err)
	}
	_, err := loadClients(t, nil)
	if err == nil || !strings.Contains(err.Error(), "AUTH_USERNAME") || !strings.Contains(err.Error(), "CLIENTS_FILE") {
		t.Fatalf("no clients at all: err = %v", err)
	}
}
