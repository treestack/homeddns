# Proposal

## Why

Single-provider builds save about 5 MB per binary but cost a separate file per provider in package `main`, a tag-constant test file pair per provider, an extra mise task and an extra step when adding a provider. For a home DynDNS server the size saving does not justify that structure.

## What Changes

- **BREAKING** (build only): the build tags `single_provider`, `netcup_ccp` and `aws_route53` are removed. Every build includes all providers.
- `main.go` imports the provider packages directly; the `provider_<name>.go` files and their tag-constant tests are deleted.
- The `test:tags` mise task and the `TAGS` variable of `mise run build` are removed.
- README: no single-provider builds; "Adding a provider" becomes two steps plus one import line.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `provider-plugin-system`: the requirement "Single-provider builds" is removed.
- `provider-route53`: "Registration" is replaced by "Provider name", which no longer mentions single-provider builds.

## Impact

- Code: `main.go`, deletion of 7 files in the repository root, `internal/provider/provider.go` package comment.
- Tooling and docs: `mise.toml`, `README.md`.
- Runtime behaviour, settings and the HTTP API are unchanged. The default-provider rule stays as it is.
