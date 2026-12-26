# Proposal

## Why

HomeDDNS watches the `<NAME>_FILE` secret files and swaps the provider and the login at runtime when they change. For a service that handles a few requests per hour and starts in well under a second, a restart applies rotated secrets just as well. The reload machinery costs a lot to keep: a watcher with settling logic, a provider wrapper that swaps safely while requests run, swappable credentials, a setting, a spec of 11 requirements and their tests.

## What Changes

- **BREAKING:** changed secret files are applied only by a restart. The watcher, the swappable provider and the swappable login are removed.
- **BREAKING:** the setting `SECRET_RELOAD_INTERVAL` is removed. A value left in the environment is ignored.
- `<NAME>_FILE` itself stays: secrets are still read from files at startup.
- Docs explain how to apply a rotated secret: restart the container or service, or `kubectl rollout restart` (or a controller like Reloader) on Kubernetes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `secret-reload`: retired; all its requirements are removed.

## Impact

- Code removed: `internal/secretreload`, `reload.go`, `internal/provider/reloadable.go`, and their tests. Also `config.Config.SecretFiles`, `SecretReloadInterval`, `config.SecretFiles`, `auth.Config.Credentials`, `server.Config.Credentials` and `auth.Credentials.Set`.
- Docs: `docs/secrets.md` (reload section replaced by "Rotating secrets"), `docs/settings.md`, `docs/troubleshooting.md`, `CHANGELOG.md` (Removed, **Breaking:**).
