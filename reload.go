package main

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/provider"
	"github.com/treestack/homeddns/internal/secretreload"
)

// withSecretReload returns the provider and the server credentials to use.
// When settings come from <NAME>_FILE files and reloading is on, both follow
// changes of those files until the returned provider is closed; closing it
// stops the watching first.
func withSecretReload(ctx context.Context, registry *provider.Registry, cfg *config.Config, p provider.Provider) (provider.Provider, *auth.Credentials, error) {
	credentials := auth.NewCredentials(cfg.Username, cfg.Password)
	if cfg.SecretReloadInterval <= 0 || len(cfg.SecretFiles) == 0 {
		return p, credentials, nil
	}

	reloadable := provider.NewReloadable(p)
	watcher := &secretreload.Watcher{
		Files:    cfg.SecretFiles,
		Interval: cfg.SecretReloadInterval,
		Settings: cfg.Settings,
		Read:     config.ReadSecretFile,
		NewProvider: func(ctx context.Context, settings provider.Settings) (provider.Provider, error) {
			return registry.New(ctx, cfg.Provider, settings)
		},
		Provider:    reloadable,
		Credentials: credentials,
	}
	stop, err := watcher.Start(ctx)
	if err != nil {
		_ = p.Close(ctx)
		return nil, nil, err
	}
	reloadable.BeforeClose = stop
	slog.Info("watching secret files for changes",
		"settings", strings.Join(slices.Sorted(maps.Keys(cfg.SecretFiles)), ","),
		"interval", cfg.SecretReloadInterval.String())
	return reloadable, credentials, nil
}
