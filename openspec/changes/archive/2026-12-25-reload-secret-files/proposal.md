# Proposal

## Why

Secret managers such as OpenBao and Vault rotate secrets, and short-lived
(dynamic) credentials expire by design. With `<NAME>_FILE` settings (change
`file-based-settings`) a secret agent can keep the files current, but
HomeDDNS reads them once, so every rotation needs a restart and expiring
credentials would fail under a running server.

## What Changes

- HomeDDNS watches the files named by `<NAME>_FILE` settings and applies
  changed secrets without a restart: the server's `AUTH_USERNAME` and
  `AUTH_PASSWORD`, and the provider credentials.
- A new setting `SECRET_RELOAD_INTERVAL` (seconds, default 10, `0` turns
  reloading off) sets how often the files are checked.
- A change is applied only after it was seen unchanged in two consecutive
  checks, so credentials made of several files (an AWS key pair) are not
  applied half rotated.
- A new provider is created from the new values and replaces the old one;
  running requests finish with the old provider, which is then released.
- An unreadable, missing or empty file, or a provider that cannot be created,
  keeps the running credentials, logs a warning and is retried.
- Only settings given as `<NAME>_FILE` at startup are watched. Everything
  else, including direct values, still needs a restart.
- Documentation: the Secrets page describes reloading with OpenBao/Vault
  Agent, including dynamic credentials.

## Capabilities

### New Capabilities
- `secret-reload`: watching secret files and applying changed credentials to
  the running server and provider.

### Modified Capabilities

None. The new setting is specified in `secret-reload`.

## Impact

- New reloading provider wrapper in `internal/provider`; `internal/auth`
  reads its credentials through a replaceable source; a watcher package;
  wiring and shutdown order in `main.go`.
- Depends on `file-based-settings` (the `_FILE` lookup and its file reader).
- Docs: `docs/secrets.md`, `docs/settings.md`, `docs/troubleshooting.md`.
- No new dependency: polling uses the standard library.
