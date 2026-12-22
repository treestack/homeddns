# Design

## Context

The repository is empty apart from OpenSpec; the required behaviour is in this change's specs, see proposal.md for motivation. Toolchain conventions: Go, mise for all tasks, a static binary without cgo.

## Goals / Non-Goals

**Goals:**
- A core that does not know any concrete provider. Adding a provider means adding one package and one build-tag file.
- Update logic that can be tested without HTTP and without a real DNS service.
- Few dependencies: standard library plus `golang.org/x/net/publicsuffix`.

**Non-Goals:**
- Runtime-loaded plugins or external provider processes.
- Persistence: rate-limit and session state stay in memory and reset on restart.
- Multiple users or per-user hostname permissions.
- Packaging, CI and Route53 (follow-up changes).

## Decisions

### Module path
The code is open source at `https://github.com/treestack/homeddns`; the Go module is `github.com/treestack/homeddns`, so `go install` works directly. Image names, registry and CI platform are decided in the packaging and CI changes.

### Package layout
```
main.go                       CLI entry point (flags, commands, exit codes)
internal/config               settings lookup (options file → env), typed Config, validation
internal/logging              slog setup, level parsing, secret redaction helper
internal/provider             contract, Record type, ErrNotFound, registry, aliases, default selection
internal/provider/netcup      netcup CCP provider (self-registers in init)
internal/providers            one file per provider: blank import guarded by build tags
internal/hostname             normalisation, validation, zone split, allowlist
internal/clientip             address parsing, public check, trusted-proxy resolver
internal/auth                 Basic Auth middleware, failure limiter
internal/update               update use case: addresses → provider calls → Result (no HTTP)
internal/server               HTTP mux, request → update input, Result → response, lifecycle
```
`internal/update` is the core of the system and depends only on `provider`, `hostname` and `clientip`. The HTTP layer just translates between the request and the response. *Alternative:* one handler package doing parsing, policy and provider calls. Rejected because every rule would then need HTTP-level tests.

### Provider contract
A Go interface with `Name`, `Get(ctx, zone, fqdn, type)`, `Upsert(ctx, zone, Record) (changed bool, err)`, `Delete(ctx, zone, Record)` (conditional on `Record.Value`), and `Close(ctx)`. A missing record is the sentinel `provider.ErrNotFound`. A factory has the signature `func(ctx, Settings) (Provider, error)`, where `Settings` is the lookup function from `internal/config`. This lets providers load their own credentials without importing `config`. *Alternative:* a typed per-provider config parsed by the core. Rejected because the core would then have to know every provider's settings.

### Registry and build tags
Providers call `provider.Register(name, factory)` from `init`; a duplicate name panics, which fails startup. `internal/providers/netcup.go` blank-imports the netcup package under `//go:build !single_provider || netcup_ccp`. A single-provider build uses `-tags single_provider,netcup_ccp`, a default build includes everything. Each new provider adds one such file with its own tag. *Alternative:* per-provider tags of the form `(!a && !b) || a`. Rejected because every provider file has to list every other provider.

Aliases (`route53` → `aws_route53`) live in the registry as a small map, so selection logic stays in one place.

### Settings lookup
`config.Load` builds one lookup: a non-empty option from the Home Assistant options file wins, otherwise the environment. Everything (core settings, provider factories, log level) reads through it. The JSON values are converted to text with their natural formatting (`true`, `60`, strings unchanged).

### CLI without a framework
The commands are few: `server [--port]`, `update <host> [--type]`, `version`, and the global `--list-providers`. Parsing uses the standard `flag` package with a small dispatcher, and no argument means `server`. *Alternative:* a CLI library (kong, cobra). Rejected because one more dependency doesn't pay off for four commands.

### Update flow
`update.Service.Apply(ctx, Input) Result`. Input holds the hostname as requested, the explicit `myip`/`myipv6` and the resolved client address. Result holds the status (`good`, `nochg`, `notfqdn`, `nohost`, `911`), the applied addresses and the log details. Steps follow the order in the update-api spec, with one shared 30 s context for all provider calls. Stale-record cleanup runs after a successful single-family update and only logs.

The server maps the Result to the HTTP status and body. The endpoint kind (`/nic/update` vs. path) decides whether addresses are appended. Authentication runs as middleware before the handler. The method check sits in the handler, after authentication.

### Hostname validation
The checks are added in `internal/hostname` (labels, length, wildcard position). Zone detection uses `DOMAIN` first, then `publicsuffix.EffectiveTLDPlusOne`. Allowlist matching is a pure function with table tests.

### Failed-login limiter
A map from `netip.Addr` to {count, window start} behind a mutex, with an injectable clock for tests. It is pruned when it exceeds 1024 entries. It is checked before the credentials are parsed, so a blocked client gets 429 even with valid credentials. Credentials are compared as SHA-256 digests with `crypto/subtle`, so different lengths don't leak through timing.

### netcup session handling
One mutex guards the session for the duration of each API call, including a login and retry it may need. This serialises netcup calls, which is fine at DynDNS request rates and rules out parallel logins. The read and write of one upsert are separate calls, so another request may run between them; for a single router updating its own records this does not matter, and the write carries the record ID it read. Rate-limited calls are not retried, as a retry would only add load. The session is replaced if it has been idle for more than 10 minutes, and a rejected call is retried once after a fresh login. Tests use an `httptest` server that mimics the JSON envelope, so session expiry and rate limits can be simulated.

### Logging
`log/slog` with a text handler on stdout and a `LevelVar` that is re-set after the settings are loaded. Messages use structured attributes (`hostname=…`, `ip=…`) instead of printf strings. Secret values are never passed to the logger. Options-file debugging goes through a redaction helper keyed on the sensitive name patterns.

### Version
`main.version` defaults to `dev` and is set with `-ldflags -X` by the mise build task. Where that value comes from (a `VERSION` file, git) is decided in the release change.

## Risks / Trade-offs

- [Hostname validation answers `notfqdn` for names some clients might send, e.g. with underscores] → Such names cannot hold A/AAAA records meaningfully; the behaviour is in the specs and will be in the documentation.
- [The netcup mutex serialises all provider calls; a hanging API call blocks other updates] → Each API call has a 30 s HTTP timeout and the request context limits the total.
- [The Public Suffix List is compiled in and ages with the `x/net` version] → Keep the dependency current. `DOMAIN` overrides it for unusual zones.
- [In-memory rate limiting resets on restart and is per instance] → Acceptable for a single-replica home service. Documented as a non-goal.
- [Partial dual-stack failures leave one record changed] → Logged explicitly (update-api spec). A rollback would need another provider call that can also fail.

## Migration Plan

Nothing is deployed by this change; images and deployment come with the packaging change.

## Open Questions

- Version number of the first release of the rewrite (e.g. 0.4.0 or 1.0.0). This is decided in the release change.
