package route53

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
)

// isolateAWS keeps the SDK away from the developer's real AWS setup.
func isolateAWS(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_REGION",
		"AWS_DEFAULT_REGION", "AWS_PROFILE", "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_ROLE_ARN"} {
		t.Setenv(name, "")
	}
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
}

func settings(values map[string]string) provider.Settings {
	return func(name string) string { return values[name] }
}

func TestStaticKeysAndRegionFromSettings(t *testing.T) {
	isolateAWS(t)
	cfg, err := loadConfig(context.Background(), settings(map[string]string{
		"AWS_ACCESS_KEY_ID":     "AKIDEXAMPLE",
		"AWS_SECRET_ACCESS_KEY": "secret-example",
		"AWS_SESSION_TOKEN":     "token-example",
		"AWS_REGION":            "eu-central-1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	creds, err := cfg.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.AccessKeyID != "AKIDEXAMPLE" || creds.SecretAccessKey != "secret-example" || creds.SessionToken != "token-example" {
		t.Fatalf("credentials not taken from settings: %+v", creds.AccessKeyID)
	}
	if cfg.Region != "eu-central-1" {
		t.Fatalf("region = %q", cfg.Region)
	}
}

func TestSettingsWinOverEnvironment(t *testing.T) {
	isolateAWS(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDENV")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "env-secret")
	cfg, _ := loadConfig(context.Background(), settings(map[string]string{
		"AWS_ACCESS_KEY_ID": "AKIDSETTING", "AWS_SECRET_ACCESS_KEY": "setting-secret",
	}))
	creds, _ := cfg.Credentials.Retrieve(context.Background())
	if creds.AccessKeyID != "AKIDSETTING" {
		t.Fatalf("access key = %q, want the one from the settings", creds.AccessKeyID)
	}
}

func TestDefaultChainAndRegion(t *testing.T) {
	isolateAWS(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDENV")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "env-secret")
	cfg, err := loadConfig(context.Background(), settings(nil))
	if err != nil {
		t.Fatal(err)
	}
	creds, err := cfg.Credentials.Retrieve(context.Background())
	if err != nil || creds.AccessKeyID != "AKIDENV" {
		t.Fatalf("default chain not used: %q, %v", creds.AccessKeyID, err)
	}
	if cfg.Region != defaultRegion {
		t.Fatalf("region = %q, want %q", cfg.Region, defaultRegion)
	}
}

func TestFactoryRegisteredWithZoneID(t *testing.T) {
	isolateAWS(t)
	var logs bytes.Buffer
	logging.Init(&logs)
	logging.SetLevel("debug")
	t.Cleanup(func() { logging.Init(os.Stderr); logging.SetLevel("info") })

	p, err := provider.Default.New(context.Background(), Name, settings(map[string]string{
		"AWS_ACCESS_KEY_ID":     "AKIDEXAMPLE",
		"AWS_SECRET_ACCESS_KEY": "secret-example",
		"ROUTE53_ZONE_ID":       "/hostedzone/Z0123456789ABC",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != Name || p.(*Client).fixedZone != "Z0123456789ABC" {
		t.Fatalf("provider = %s, zone %q", p.Name(), p.(*Client).fixedZone)
	}
	if err := p.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), "secret-example") || strings.Contains(logs.String(), "AKIDEXAMPLE") {
		t.Fatalf("credentials logged:\n%s", logs.String())
	}
	if name, err := provider.Default.Resolve("route53"); err != nil || name != Name {
		t.Fatalf("alias route53 = %q, %v", name, err)
	}
}

func TestStaticKeysFromFiles(t *testing.T) {
	isolateAWS(t)
	file := func(content string) string {
		path := filepath.Join(t.TempDir(), "secret")
		if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	vars := map[string]string{
		"AWS_ACCESS_KEY_ID_FILE":     file("AKIAEXAMPLE"),
		"AWS_SECRET_ACCESS_KEY_FILE": file("secret-key"),
		"AWS_SESSION_TOKEN_FILE":     file("session"),
	}
	settings := config.NewSettings(nil, func(name string) string { return vars[name] })
	cfg, err := loadConfig(context.Background(), settings)
	if err != nil {
		t.Fatal(err)
	}
	creds, err := cfg.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.AccessKeyID != "AKIAEXAMPLE" || creds.SecretAccessKey != "secret-key" || creds.SessionToken != "session" {
		t.Error("the static credentials do not match the files")
	}
}

func TestHalfAKeyPairFailsStartup(t *testing.T) {
	tests := []struct {
		name            string
		given           map[string]string
		wantNamed       string
		wantNotNamed    string
		wantFileVariant string
	}{
		{
			name:            "only the access key ID",
			given:           map[string]string{"AWS_ACCESS_KEY_ID": "AKIDEXAMPLE"},
			wantNamed:       "AWS_SECRET_ACCESS_KEY",
			wantNotNamed:    "AKIDEXAMPLE",
			wantFileVariant: "AWS_SECRET_ACCESS_KEY_FILE",
		},
		{
			name:            "only the secret key",
			given:           map[string]string{"AWS_SECRET_ACCESS_KEY": "secret-example"},
			wantNamed:       "AWS_ACCESS_KEY_ID",
			wantNotNamed:    "secret-example",
			wantFileVariant: "AWS_ACCESS_KEY_ID_FILE",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			isolateAWS(t)
			// The default chain would find these and hide the mistake.
			t.Setenv("AWS_ACCESS_KEY_ID", "AKIDENV")
			t.Setenv("AWS_SECRET_ACCESS_KEY", "env-secret")

			_, err := loadConfig(context.Background(), settings(test.given))
			if err == nil {
				t.Fatal("loadConfig succeeded, want an error about the missing setting")
			}
			for _, want := range []string{test.wantNamed, test.wantFileVariant} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %s", err, want)
				}
			}
			if strings.Contains(err.Error(), test.wantNotNamed) {
				t.Errorf("error %q holds the credential", err)
			}
		})
	}
}
