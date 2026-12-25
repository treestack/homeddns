# Proposal

## Why

Secrets reach HomeDDNS as environment variables, which leak through
`docker inspect`, `/proc/<pid>/environ` and crash dumps. Docker and
Kubernetes secrets, and agents such as OpenBao Agent or Vault Agent, deliver
secrets as files. Reading a secret from a file is the common convention
(`POSTGRES_PASSWORD_FILE`) and is also the base for reloading rotated
secrets without a restart (see the change `reload-secret-files`).

## What Changes

- Each secret setting accepts a `<NAME>_FILE` variant naming a file whose
  content is the value: `AUTH_USERNAME`, `AUTH_PASSWORD`,
  `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY`, `NETCUP_API_PASSWORD`,
  `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` and
  `CLOUDFLARE_API_TOKEN`. Other settings do not get a `_FILE` variant.
- The variant is resolved in the settings lookup, so it works for the server
  credentials and for every provider, and from the environment and the Home
  Assistant options file alike.
- A missing, unreadable or empty file, or a value given both directly and by
  file, fails startup with an error that names the setting and the file but
  never shows contents.
- The documentation gains a "Secrets" page: Docker and Kubernetes secrets,
  and OpenBao/Vault Agent templates that render one file per secret.

## Capabilities

### New Capabilities
- `secret-files`: reading secret settings from files named by `<NAME>_FILE`.

### Modified Capabilities

None. The existing `configuration` requirements are unchanged; `secret-files`
adds a lookup step below them.

## Impact

- `internal/config/settings.go`: `NewSettings` resolves `_FILE` variants.
- Tests for the lookup and for each provider's credentials via a file.
- Docs: `docs/settings.md`, new `docs/secrets.md`, `docs/providers.md`,
  `docs/installation.md` (Kubernetes mount example), `homeddns/DOCS.md` only
  if the add-on gains the option (it does not).
- No new dependency. The Home Assistant add-on is unchanged: it has no
  secrets mount.
