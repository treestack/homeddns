# Proposal

## Why

HomeDDNS is a self-hosted DynDNS server for home labs: routers and other dyndns2 clients update A/AAAA records of a domain the user already owns, through that domain's DNS provider. It is inspired by markussiebert's original HomeDDNS. This first change delivers a working server with the netcup provider, built on a provider plugin system so further DNS services can be added without touching the core.

## What Changes

- New Go module with an MIT `LICENSE`, `go.mod`, a mise toolchain (`go`) and basic mise tasks (`build`, `test`, `fmt`, `run`).
- Provider plugin system: a provider contract (get / upsert-if-changed / conditional delete / close), a compile-time registry with self-registering providers, selection by name with aliases, and build tags so a binary can contain a single provider.
- netcup CCP provider with shared, proactively refreshed API sessions, retry-once on rejected sessions, delta-only record updates and credentials from settings or a credentials file.
- HTTP DynDNS server: `/nic/update` (dyndns2) and `/<hostname>` (UniFi) update endpoints, `/health`, dyndns2 response words, optional native TLS, graceful shutdown.
- Hostname policy: normalisation, zone detection (`DOMAIN` or Public Suffix List), and an `ALLOWED_HOSTNAMES` allowlist with `*.suffix` patterns.
- Authentication: HTTP Basic Auth with constant-time comparison and per-client failed-login limiting.
- Client address handling: `myip` / `myipv6`, automatic detection from the connection or from `X-Forwarded-For` behind `TRUSTED_PROXIES`, and rejection of non-public addresses unless allowed.
- Optional stale-record cleanup of the other address family after a single-family update.
- Configuration from environment variables and the Home Assistant options file through one settings lookup.
- CLI: `server` (default), `update <hostname>`, `version`, `--list-providers`.
- Levelled logging that never writes secrets.
- Requested hostnames are normalised (trailing dot stripped) and validated; syntactically invalid hostnames answer `notfqdn`.

Out of scope, planned as follow-up changes: AWS Route53 provider, container image (ko), Home Assistant add-on files, Kubernetes manifests, GoReleaser, CI pipelines and the release flow, user documentation (README, router guides).

## Capabilities

### New Capabilities
- `provider-plugin-system`: the provider contract, registry, selection, aliases and single-provider builds.
- `provider-netcup`: DNS record management through the netcup CCP API.
- `update-api`: HTTP update endpoints, request flow, response protocol and the health endpoint.
- `hostname-policy`: hostname normalisation and validation, zone detection and the hostname allowlist.
- `authentication`: Basic Auth and failed-login rate limiting.
- `client-address`: selection, parsing and validation of target addresses and reverse-proxy-aware client address resolution.
- `stale-record-cleanup`: optional removal of the other address family's record.
- `configuration`: settings sources, precedence, names, defaults and validation.
- `server-runtime`: listener, TLS, timeouts and lifecycle.
- `cli`: commands and flags of the binary.
- `logging`: log levels, output and secret hygiene.

### Modified Capabilities

None (no existing specs).

## Impact

- New code in an empty repository: `main.go`, `internal/...`, tests, `go.mod`, `mise.toml`, `LICENSE`.
- Dependencies: a CLI parser and `golang.org/x/net/publicsuffix`; everything else from the Go standard library.
- External systems: netcup CCP JSON API; a public "what is my IP" service for the `update` command.
- Compatibility: standard dyndns2 clients (inadyn, UniFi, Fritz!Box) work with their usual update URLs and response handling.
