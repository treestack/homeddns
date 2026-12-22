# Design

## Context

The repository has no CI and no release tooling. All developer tasks run through mise, which pins Go. The binary is already static (`CGO_ENABLED=0`, tag `netgo`) and gets its version through `-X main.version`. It needs CA certificates for HTTPS to netcup, AWS and the address lookup services, listens on 8053 by default, and reads optional files from `/ssl/`, `/data/options.json` and `~/.homeddns/`.

## Goals / Non-Goals

**Goals:**
- One source of tool versions for local work and CI.
- The image contains the same binary as the release archives.
- Releases need no stored secrets.
- A broken commit can never be released.

**Non-Goals:**
- Home Assistant add-on, Kubernetes manifests and Helm charts (later changes).
- macOS and Windows binaries, Linux packages (deb/rpm), Homebrew.
- Automatic version bumps or release PRs; the maintainer chooses the version by tagging.
- Dependabot or Renovate configuration.

## Decisions

### Tools pinned in mise, also in CI
GoReleaser, actionlint, cosign, syft and govulncheck are pinned in `mise.toml`. CI uses the mise GitHub action and runs the same mise tasks as developers, instead of separate setup actions with their own versions. Alternative considered: `goreleaser/goreleaser-action`; rejected because it would pin GoReleaser a second time.

### Image built from the release binary with a Dockerfile
GoReleaser builds the binaries once; a Dockerfile copies the binary of each platform onto `gcr.io/distroless/static-debian13:nonroot` (pinned by digest). That base has CA certificates, time zone data and the `nonroot` user (UID 65532), and nothing else. The Dockerfile has only `COPY` steps, so cross-platform image builds need buildx but no QEMU emulation. Alternatives considered: `ko` (builds its own binary, so the image would not contain the release binary) and `scratch` (needs CA certificates and a user set up by hand).

The image sets `ENTRYPOINT ["/homeddns"]` without `CMD`, so the default is the server and arguments such as `version` or `--list-providers` work directly.

### GoReleaser configuration
- One build: `linux` × `amd64`, `arm64`, `arm` with `goarm: 7`; `-trimpath`, tag `netgo`, `-s -w -X main.version={{.Version}}`, `mod_timestamp` from the commit for reproducible builds.
- Archives `homeddns_{{.Version}}_linux_{{.Arch}}{{if .Arm}}v{{.Arm}}{{end}}.tar.gz` with `LICENSE` and `README.md`.
- `checksum`, `sboms` (syft, per archive, SPDX JSON), `signs` (cosign `sign-blob --bundle` of the checksum file), `docker_signs` (cosign on the pushed image digests).
- Image tags from templates: `{{.Version}}` always, `{{.Major}}.{{.Minor}}` and `latest` only when `{{.Prerelease}}` is empty.
- `release.prerelease: auto` and `changelog.use: git` with groups for `feat` and `fix` and exclusion of `docs`, `test` and `chore` commits.

The exact keys for the multi-platform image (`dockers_v2` versus `dockers` plus `docker_manifests`) are settled during implementation with `goreleaser check` against the pinned version.

### Workflows
- `ci.yml` on push to `main` and on pull requests, with `permissions: contents: read`. Steps: `fmt:check`, `go vet`, `test`, `test:race`, `vuln`, `lint:actions`, `release:check` and `goreleaser build --snapshot` for all targets.
- `release.yml` on tags `v[0-9]+.[0-9]+.[0-9]+*`. A `test` job runs the same checks; the `release` job needs it and has `contents: write`, `packages: write` and `id-token: write`. It logs in to ghcr.io with `GITHUB_TOKEN`, sets up buildx and runs `goreleaser release --clean`.
- Third-party actions are pinned to full commit SHAs with the version as a comment.
- `concurrency` cancels superseded CI runs of the same branch, never release runs.

### Keyless signing
cosign uses the workflow's OIDC token (Fulcio certificate, Rekor transparency log). The certificate identity is `https://github.com/treestack/homeddns/.github/workflows/release.yml@refs/tags/<tag>`. The README shows the `cosign verify` and `verify-blob` commands with `--certificate-identity-regexp` for that workflow and `--certificate-oidc-issuer https://token.actions.githubusercontent.com`.

## Risks / Trade-offs

- [The first image push creates a private ghcr.io package] → After the first release, a maintainer makes the package public once and links it to the repository; the README states the image location.
- [A Sigstore outage blocks a release] → The run fails, possibly after the image was pushed but before it was signed. Re-running the workflow for the same tag pushes the same image again and signs it; the README's verification only applies once the run succeeded.
- [Changelog quality depends on commit messages] → The repository already uses conventional commit prefixes.
- [A tag on an untested commit] → The release job depends on the test job in the same workflow.
- [Distroless base updates] → The digest is pinned; updating it is a deliberate commit.
