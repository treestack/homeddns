package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSecret(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// fileEnv is like env but without the direct credentials.
func fileEnv(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestReadSecretFileContent(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"plain", "s3cret", "s3cret"},
		{"newline", "s3cret\n", "s3cret"},
		{"crlf", "s3cret\r\n", "s3cret"},
		{"several line breaks", "s3cret\n\n", "s3cret"},
		{"leading and inner whitespace", " a b", " a b"},
		{"trailing space kept", "a ", "a "},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ReadSecretFile(writeSecret(t, test.content))
			if err != nil || got != test.want {
				t.Errorf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestReadSecretFileErrors(t *testing.T) {
	for name, path := range map[string]string{
		"missing": filepath.Join(t.TempDir(), "nope"),
		"empty":   writeSecret(t, ""),
		"newline": writeSecret(t, "\n"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadSecretFile(path)
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("want an error naming %s, got %v", path, err)
			}
		})
	}
}

func TestSecretFromFile(t *testing.T) {
	path := writeSecret(t, "s3cret\n")
	settings := NewSettings(nil, fileEnv(map[string]string{"AUTH_PASSWORD_FILE": path}))
	if got := settings("AUTH_PASSWORD"); got != "s3cret" {
		t.Errorf("AUTH_PASSWORD = %q", got)
	}
	if got := settings("AUTH_USERNAME"); got != "" {
		t.Errorf("AUTH_USERNAME = %q, want empty", got)
	}
}

func TestDirectValueWinsTheLookup(t *testing.T) {
	path := writeSecret(t, "from-file")
	settings := NewSettings(nil, fileEnv(map[string]string{"AUTH_PASSWORD": "direct", "AUTH_PASSWORD_FILE": path}))
	if got := settings("AUTH_PASSWORD"); got != "direct" {
		t.Errorf("AUTH_PASSWORD = %q", got)
	}
}

func TestNoFileVariantForOtherSettings(t *testing.T) {
	path := writeSecret(t, "9000")
	settings := NewSettings(nil, fileEnv(map[string]string{"PORT_FILE": path, "DOMAIN_FILE": path}))
	if settings("PORT") != "" || settings("DOMAIN") != "" {
		t.Error("PORT and DOMAIN must not have a file variant")
	}
}

func TestSecretFileFromOptions(t *testing.T) {
	path := writeSecret(t, "the-key")
	settings := NewSettings(map[string]string{"NETCUP_API_KEY_FILE": path}, fileEnv(nil))
	if got := settings("NETCUP_API_KEY"); got != "the-key" {
		t.Errorf("NETCUP_API_KEY = %q", got)
	}
}

func TestSecretFileReadOnEachLookup(t *testing.T) {
	path := writeSecret(t, "one")
	settings := NewSettings(nil, fileEnv(map[string]string{"CLOUDFLARE_API_TOKEN_FILE": path}))
	if settings("CLOUDFLARE_API_TOKEN") != "one" {
		t.Fatal("first read failed")
	}
	if err := os.WriteFile(path, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := settings("CLOUDFLARE_API_TOKEN"); got != "two" {
		t.Errorf("after change = %q, want two", got)
	}
}

func TestAllSecretNamesHaveFileVariants(t *testing.T) {
	for _, name := range SecretNames {
		path := writeSecret(t, "value-of-"+name)
		settings := NewSettings(nil, fileEnv(map[string]string{name + "_FILE": path}))
		if got := settings(name); got != "value-of-"+name {
			t.Errorf("%s = %q", name, got)
		}
	}
	if len(SecretNames) != 9 {
		t.Errorf("want 9 secret settings, have %d", len(SecretNames))
	}
}

func TestLoadSecretFileFailures(t *testing.T) {
	good := writeSecret(t, "fine")
	missing := filepath.Join(t.TempDir(), "missing")
	empty := writeSecret(t, "\n")
	login := map[string]string{"AUTH_USERNAME": "dyndns", "AUTH_PASSWORD": "pw"}
	with := func(extra map[string]string) map[string]string {
		vars := map[string]string{}
		for k, v := range login {
			vars[k] = v
		}
		for k, v := range extra {
			vars[k] = v
		}
		return vars
	}
	tests := []struct {
		name string
		vars map[string]string
		want []string
	}{
		{"both forms", with(map[string]string{"AUTH_PASSWORD_FILE": good}), []string{"AUTH_PASSWORD", "AUTH_PASSWORD_FILE"}},
		{"missing file", with(map[string]string{"NETCUP_API_KEY_FILE": missing}), []string{"NETCUP_API_KEY_FILE", missing}},
		{"empty file", with(map[string]string{"NETCUP_API_KEY_FILE": empty}), []string{"NETCUP_API_KEY_FILE", empty}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			captureLogs(t)
			_, err := Load(testRegistry(), fileEnv(test.vars))
			if err == nil {
				t.Fatal("want an error")
			}
			for _, part := range test.want {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not name %q", err, part)
				}
			}
		})
	}
}

func TestEmptyFileVariantIsNotSet(t *testing.T) {
	captureLogs(t)
	config, err := Load(testRegistry(), env(map[string]string{"AUTH_PASSWORD_FILE": ""}))
	if err != nil || config.Password != "s3cret-pass" {
		t.Errorf("got %+v, %v", config, err)
	}
}

func TestLoadCredentialsFromFiles(t *testing.T) {
	captureLogs(t)
	vars := map[string]string{
		"AUTH_USERNAME_FILE": writeSecret(t, "router\n"),
		"AUTH_PASSWORD_FILE": writeSecret(t, "p4ss\n"),
	}
	config, err := Load(testRegistry(), fileEnv(vars))
	if err != nil {
		t.Fatal(err)
	}
	if config.Username != "router" || config.Password != "p4ss" {
		t.Errorf("credentials = %q / %q", config.Username, config.Password)
	}
	if err := config.RequireCredentials(); err != nil {
		t.Error(err)
	}
}

func TestSecretContentNeverLogged(t *testing.T) {
	logs := captureLogs(t)
	const secret = "very-secret-file-content"
	vars := map[string]string{
		"LOG_LEVEL":          "debug",
		"AUTH_USERNAME":      "dyndns",
		"AUTH_PASSWORD_FILE": writeSecret(t, secret),
	}
	if _, err := Load(testRegistry(), fileEnv(vars)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), secret) {
		t.Errorf("log contains the secret:\n%s", logs)
	}
	// Errors never show the content either.
	bad := map[string]string{"AUTH_PASSWORD": secret, "AUTH_PASSWORD_FILE": writeSecret(t, secret)}
	if _, err := Load(testRegistry(), env(bad)); err == nil || strings.Contains(err.Error(), secret) {
		t.Errorf("error %v", err)
	}
}

func TestSecretReloadInterval(t *testing.T) {
	file := writeSecret(t, "pw")
	base := func(extra map[string]string) func(string) string {
		vars := map[string]string{"AUTH_USERNAME": "u", "AUTH_PASSWORD_FILE": file}
		for k, v := range extra {
			vars[k] = v
		}
		return fileEnv(vars)
	}
	tests := []struct {
		name  string
		value string
		want  int // seconds
		fails bool
	}{
		{"default", "", 10, false},
		{"set", "3", 3, false},
		{"off", "0", 0, false},
		{"not a number", "soon", 0, true},
		{"negative", "-1", 0, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			captureLogs(t)
			config, err := Load(testRegistry(), base(map[string]string{"SECRET_RELOAD_INTERVAL": test.value}))
			if test.fails {
				if err == nil || !strings.Contains(err.Error(), "SECRET_RELOAD_INTERVAL") {
					t.Fatalf("want an error naming SECRET_RELOAD_INTERVAL, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := int(config.SecretReloadInterval.Seconds()); got != test.want {
				t.Errorf("interval = %ds, want %ds", got, test.want)
			}
		})
	}
}

func TestWatchedSecretFiles(t *testing.T) {
	captureLogs(t)
	password := writeSecret(t, "pw")
	token := writeSecret(t, "tok")
	config, err := Load(testRegistry(), fileEnv(map[string]string{
		"AUTH_USERNAME":             "u",
		"AUTH_PASSWORD_FILE":        password,
		"CLOUDFLARE_API_TOKEN_FILE": token,
		"PORT_FILE":                 "ignored",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if len(config.SecretFiles) != 2 || config.SecretFiles["AUTH_PASSWORD"] != password ||
		config.SecretFiles["CLOUDFLARE_API_TOKEN"] != token {
		t.Errorf("watched files = %v", config.SecretFiles)
	}
}
