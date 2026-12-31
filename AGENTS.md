# AGENTS.md

Guidance for AI coding agents working in this repository. Humans: see
[README.md](README.md) for development and [docs/](docs/) for usage.

## What this is

HomeDDNS is a self-hosted DynDNS server in Go: routers send dyndns2 updates,
HomeDDNS writes A/AAAA records through a DNS provider's API (netcup, AWS
Route53, Cloudflare). It ships as a static binary, container images, a Home
Assistant add-on and Kubernetes manifests.

## Layout

- `main.go`, `selfupdate.go`, `health.go`: CLI (`server`, `update`,
  `health`, `version`, help).
- `internal/config`: settings from the environment and the Home Assistant
  options file.
- `internal/server`, `internal/update`, `internal/auth`, `internal/clientip`,
  `internal/hostname`, `internal/logging`: HTTP endpoints and update logic.
- `internal/status`: the in-memory update history behind `/status`;
  `internal/metrics`: counters and the hand-written Prometheus output.
- `internal/failure`: the reason ids of a failed update, shared by providers,
  the update logic and the status page.
- `internal/provider`: the `Provider` interface and registry;
  `internal/provider/<name>/` per provider; `providertest` holds the
  contract tests and a fake provider.
- `homeddns/` + `repository.yaml` + `Dockerfile.addon`: Home Assistant add-on.
- `deploy/kubernetes`: kustomize base, overlays and optional components.
- `openspec/specs/`: the specification of every capability (source of truth
  for behaviour); `openspec/changes/`: work in progress and the archive.
  Don't read `openspec/changes/archive/` by default: it is history, and
  `openspec/specs/` already holds its outcome. Look there only when asked,
  or to find out why a requirement was made.

## Tooling

Use mise for everything; it pins Go and all tools (`mise.toml`). Do not
install tools another way or call a system Go.

```sh
mise run fmt:check && mise run test && mise run test:race
mise exec -- go vet ./... && mise exec -- go vet -tags live ./...
mise run vuln
mise run lint:actions   # arbitre + shellcheck for .github/
mise run lint:k8s       # after changing deploy/kubernetes
mise run release:check  # after changing .goreleaser.yaml
```

Run the checks that cover your change before you call it done; CI runs all
of them.

## How changes are made

- **Spec first.** Every change in behaviour goes through an OpenSpec change
  (`openspec new change <name>`: proposal, delta specs, design if needed,
  tasks), validated with `openspec validate <name> --strict`, implemented,
  then archived by syncing the deltas into `openspec/specs/` and moving the
  change to `openspec/changes/archive/YYYY-MM-DD-<name>`. MODIFIED deltas
  must repeat the whole requirement with all its scenarios. Keep requirement
  text under 500 characters; split long requirements. Pure documentation
  and dependency bumps need no change.
- **OpenSpec issue labels.** During triage, apply `needs-spec`
  to issues that require an OpenSpec change. Before
  implementation, validate the change with
  `openspec validate <name> --strict`, link it from each
  affected issue, then replace `needs-spec` with `spec-ready`.
  One change may cover multiple issues. The labels are
  mutually exclusive. Leave both off issues that require no
  change. Missing labels never waive the spec-first rule.
- **Pull requests only.** `main` is protected: work on a branch, open a pull
  request, and let CI pass. Agents never merge pull requests and never push
  tags; a maintainer does that.
- **Commits** follow Conventional Commits (`feat:`, `fix:`, `docs:`,
  `chore:`, `ci:`, `test:`; scope optional, e.g. `feat(cloudflare):`). The
  GitHub release notes are generated from them and leave out docs, test and
  chore commits. Commit per finished task group.
- **Changelog.** Every pull request with a user-visible change adds an entry
  to the `Unreleased` section of `CHANGELOG.md` (Keep a Changelog: Added,
  Changed, Deprecated, Removed, Fixed, Security). Write for users, not
  commits: what changed and what they need to do. Mark breaking changes with
  **Breaking:**. Internal changes (CI, refactoring, tests, dependency bumps
  without user effect) get no entry.
- **Tests.** New behaviour gets a test that fails without the change.
  Providers are tested against an in-memory fake of their API and must pass
  `providertest.RunContract`. Tests that touch a real service use the `live`
  build tag and only run through `mise run test:<provider>` with explicit
  settings; never run them, or anything else against a real DNS provider,
  without the maintainer's consent.

## Rules for code

- Providers read settings only through the `provider.Settings` they get and
  register themselves in `init`; add a blank import to `main.go` and update
  `TestBuildIncludesAllProviders`.
- Secrets (passwords, API keys and tokens, session IDs, customer numbers)
  never appear in logs or error messages, not even partially.
- Prefer the standard library; a new dependency needs a reason.
- Keep the binary static (`CGO_ENABLED=0`, `netgo`).
- Pin new GitHub Actions by commit SHA with the version in a comment, and
  container base images by digest; Dependabot updates them.

## Releases

A release is a pushed `vX.Y.Z` tag. Before it, `newTag` in
`deploy/kubernetes/base/kustomization.yaml` and `version` in
`homeddns/config.yaml` must equal the version (`TAG=vX.Y.Z mise run
release:versions` checks it), and the `Unreleased` entries in
`CHANGELOG.md` must be moved under a `## [X.Y.Z] - YYYY-MM-DD` heading with
the compare links at the bottom updated. See README → Releasing.

## Documentation

The end-user documentation lives in `docs/` and is published on Read the Docs
(settings, provider setup, router setup, troubleshooting). Update it with
every user-visible change, and the add-on's `homeddns/DOCS.md` and `translations/en.yaml` with every add-on
option.
