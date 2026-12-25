package secretreload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
)

// tokenProvider remembers the secrets it was created with.
type tokenProvider struct {
	token  string
	closed atomic.Int32
}

func (p *tokenProvider) Name() string { return "fake" }
func (p *tokenProvider) Get(context.Context, string, string, string) (provider.Record, error) {
	return provider.Record{Value: p.token}, nil
}
func (p *tokenProvider) Upsert(context.Context, string, provider.Record) (bool, error) {
	return true, nil
}
func (p *tokenProvider) Delete(context.Context, string, provider.Record) error { return nil }
func (p *tokenProvider) Close(context.Context) error                           { p.closed.Add(1); return nil }

type rig struct {
	t        *testing.T
	dir      string
	watcher  *Watcher
	reload   *provider.Reloadable
	creds    *auth.Credentials
	logs     *bytes.Buffer
	created  []*tokenProvider
	failNext error
}

// newRig watches AUTH_PASSWORD and CLOUDFLARE_API_TOKEN files.
func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, dir: t.TempDir(), logs: &bytes.Buffer{}}
	logging.Init(r.logs)
	logging.SetLevel("debug")
	t.Cleanup(func() { logging.Init(os.Stderr); logging.SetLevel("info") })

	r.write("password", "old-password")
	r.write("token", "old-token")
	files := map[string]string{
		"AUTH_PASSWORD":        filepath.Join(r.dir, "password"),
		"CLOUDFLARE_API_TOKEN": filepath.Join(r.dir, "token"),
	}
	base := func(name string) string {
		if name == "AUTH_USERNAME" {
			return "dyndns"
		}
		return ""
	}
	initial := &tokenProvider{token: "old-token"}
	r.created = append(r.created, initial)
	r.reload = provider.NewReloadable(initial)
	r.creds = auth.NewCredentials("dyndns", "old-password")
	r.watcher = &Watcher{
		Files:    files,
		Interval: time.Second,
		Settings: base,
		Read:     config.ReadSecretFile,
		NewProvider: func(_ context.Context, settings provider.Settings) (provider.Provider, error) {
			if r.failNext != nil {
				return nil, r.failNext
			}
			p := &tokenProvider{token: settings("CLOUDFLARE_API_TOKEN")}
			r.created = append(r.created, p)
			return p, nil
		},
		Provider:    r.reload,
		Credentials: r.creds,
	}
	if err := r.watcher.Init(); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *rig) write(name, content string) {
	r.t.Helper()
	// Write a temporary file and rename it, like secret agents do.
	tmp := filepath.Join(r.dir, name+".tmp")
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		r.t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(r.dir, name)); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) check() { r.watcher.Check(context.Background()) }
func (r *rig) token() string {
	rec, _ := r.reload.Get(context.Background(), "z", "n", "A")
	return rec.Value
}
func (r *rig) login(p string) bool { return r.creds.Matches("dyndns", p) }

func TestNoChangeNoReload(t *testing.T) {
	r := newRig(t)
	r.check()
	r.check()
	if len(r.created) != 1 || r.token() != "old-token" {
		t.Errorf("created %d providers, token %q", len(r.created), r.token())
	}
}

func TestChangeAppliedAfterSettling(t *testing.T) {
	r := newRig(t)
	r.write("token", "new-token")
	r.write("password", "new-password")

	r.check() // seen once
	if r.token() != "old-token" || !r.login("old-password") {
		t.Fatal("applied before the change settled")
	}
	r.check() // seen twice
	if r.token() != "new-token" {
		t.Errorf("token = %q, want new-token", r.token())
	}
	if r.login("old-password") || !r.login("new-password") {
		t.Error("login not replaced")
	}
	if r.created[0].closed.Load() != 1 {
		t.Error("old provider not released")
	}
	r.check()
	if len(r.created) != 2 {
		t.Errorf("created %d providers, want 2", len(r.created))
	}
}

func TestRotationOfSeveralFilesAppliedOnce(t *testing.T) {
	r := newRig(t)
	r.write("password", "new-password")
	r.check() // password changed, token not yet
	r.write("token", "new-token")
	r.check() // different content than last time: not settled
	if len(r.created) != 1 {
		t.Fatal("applied a half rotated set")
	}
	r.check() // settled with both
	if len(r.created) != 2 || r.token() != "new-token" || !r.login("new-password") {
		t.Errorf("created %d providers, token %q", len(r.created), r.token())
	}
}

func TestRevertedChangeIsIgnored(t *testing.T) {
	r := newRig(t)
	r.write("token", "other")
	r.check()
	r.write("token", "old-token")
	r.check()
	r.check()
	if len(r.created) != 1 {
		t.Errorf("created %d providers for a change that was reverted", len(r.created))
	}
}

func TestSymlinkSwapDetected(t *testing.T) {
	r := newRig(t)
	// A Kubernetes secret volume: token -> ..data/token, ..data -> v1.
	v1, v2 := filepath.Join(r.dir, "v1"), filepath.Join(r.dir, "v2")
	for dir, content := range map[string]string{v1: "old-token", v2: "new-token"} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "token"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(r.dir, "..data")
	if err := os.Symlink(v1, link); err != nil {
		t.Skipf("cannot create symbolic links here: %v", err)
	}
	path := filepath.Join(r.dir, "volume-token")
	if err := os.Symlink(filepath.Join(link, "token"), path); err != nil {
		t.Skipf("cannot create symbolic links here: %v", err)
	}
	r.watcher.Files["CLOUDFLARE_API_TOKEN"] = path
	if err := r.watcher.Init(); err != nil {
		t.Fatal(err)
	}

	tmp := filepath.Join(r.dir, "..data_tmp")
	if err := os.Symlink(v2, tmp); err != nil {
		t.Skip(err)
	}
	if err := os.Rename(tmp, link); err != nil {
		t.Skipf("cannot replace a symbolic link here: %v", err)
	}
	r.check()
	r.check()
	if r.token() != "new-token" {
		t.Errorf("token = %q, want new-token", r.token())
	}
}

func TestBadFilesKeepOldCredentials(t *testing.T) {
	for name, content := range map[string]string{"empty": "", "only a newline": "\n"} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.write("token", content)
			for i := 0; i < 4; i++ {
				r.check()
			}
			if r.token() != "old-token" || len(r.created) != 1 {
				t.Errorf("token %q, %d providers", r.token(), len(r.created))
			}
			warnings := strings.Count(r.logs.String(), "secrets not reloaded")
			if warnings != 1 {
				t.Errorf("%d warnings, want exactly one:\n%s", warnings, r.logs)
			}
			if !strings.Contains(r.logs.String(), "CLOUDFLARE_API_TOKEN_FILE") ||
				!strings.Contains(r.logs.String(), "token") {
				t.Errorf("warning does not name the setting and the path:\n%s", r.logs)
			}
		})
	}
}

func TestMissingFileKeepsOldCredentialsAndRecovers(t *testing.T) {
	r := newRig(t)
	if err := os.Remove(filepath.Join(r.dir, "password")); err != nil {
		t.Fatal(err)
	}
	r.check()
	r.check()
	if !r.login("old-password") {
		t.Fatal("credentials changed after the file disappeared")
	}
	r.write("password", "fixed-password")
	r.check()
	r.check()
	if !r.login("fixed-password") {
		t.Error("fixed file not applied")
	}
	if !strings.Contains(r.logs.String(), "reloaded secrets") {
		t.Errorf("no info line about the reload:\n%s", r.logs)
	}
}

func TestProviderCreationFailureKeepsOldAndRetries(t *testing.T) {
	r := newRig(t)
	r.write("token", "new-token")
	r.write("password", "new-password")
	r.failNext = errors.New("bad credentials")
	r.check()
	r.check()
	r.check()
	if r.token() != "old-token" || !r.login("old-password") {
		t.Fatal("credentials changed although the provider could not be created")
	}
	if got := strings.Count(r.logs.String(), "secrets not reloaded"); got != 1 {
		t.Errorf("%d warnings, want 1", got)
	}
	r.failNext = nil
	r.check()
	if r.token() != "new-token" || !r.login("new-password") {
		t.Error("not applied on the retry")
	}
}

func TestLogsNameSettingsNeverValues(t *testing.T) {
	r := newRig(t)
	r.write("token", "secret-token-value")
	r.write("password", "secret-password-value")
	r.check()
	r.check()
	logs := r.logs.String()
	if !strings.Contains(logs, "AUTH_PASSWORD") || !strings.Contains(logs, "CLOUDFLARE_API_TOKEN") {
		t.Errorf("reload line does not name the settings:\n%s", logs)
	}
	for _, secret := range []string{"secret-token-value", "secret-password-value", "old-token", "old-password"} {
		if strings.Contains(logs, secret) {
			t.Errorf("log contains %q:\n%s", secret, logs)
		}
	}
	// A failure must not show values either.
	r.write("token", "")
	r.check()
	if strings.Contains(r.logs.String(), "secret-token-value") {
		t.Error("failure log contains a secret")
	}
}

func TestNoNewProviderAfterShutdown(t *testing.T) {
	r := newRig(t)
	r.write("token", "new-token")
	r.check() // pending
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // shutdown: the context ends first
	r.watcher.Check(ctx)
	_ = r.reload.Close(context.Background())
	r.watcher.Check(ctx)
	if len(r.created) != 1 || r.created[0].closed.Load() != 1 {
		t.Errorf("created %d providers, old closed %d times", len(r.created), r.created[0].closed.Load())
	}
}

func TestStartAndStop(t *testing.T) {
	r := newRig(t)
	r.watcher.Interval = 5 * time.Millisecond
	stop, err := r.watcher.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r.write("token", "new-token")
	deadline := time.Now().Add(3 * time.Second)
	for r.token() != "new-token" {
		if time.Now().After(deadline) {
			t.Fatal("change not applied by the background check")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	stop()
	r.write("token", "newer-token")
	time.Sleep(50 * time.Millisecond)
	if r.token() != "new-token" {
		t.Error("checks continued after stop")
	}
}

func TestStartNeedsReadableFilesAndInterval(t *testing.T) {
	r := newRig(t)
	r.watcher.Interval = 0
	if _, err := r.watcher.Start(context.Background()); err == nil {
		t.Error("want an error for interval 0")
	}
	r.watcher.Interval = time.Second
	if err := os.Remove(filepath.Join(r.dir, "token")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.watcher.Start(context.Background()); err == nil {
		t.Error("want an error for a missing file")
	}
}
