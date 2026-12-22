# Proposal

## Why

HomeDDNS can only be used by building it from source. Users need ready-made binaries and a container image, and maintainers need every change checked automatically and a repeatable way to publish a release.

## What Changes

- GitHub Actions CI on every push to `main` and every pull request: format check, vet, tests, race tests, a vulnerability scan and a snapshot build of the release artifacts.
- GoReleaser builds the release: static binaries for Linux amd64, arm64 and armv7 as archives, a checksum file, an SBOM per archive and a changelog grouped from the commit messages.
- A multi-architecture container image `ghcr.io/treestack/homeddns` on a minimal non-root base, tagged with the version, `<major>.<minor>` and `latest`.
- Keyless cosign signatures for the image and the checksum file, issued for the release workflow through GitHub's OIDC identity.
- Release flow: pushing a tag `vX.Y.Z` publishes the GitHub release and the image. The first release is `v0.1.0`. Pre-release tags (`v0.2.0-rc.1`) publish a pre-release and do not move `latest`.
- mise tasks to check the GoReleaser configuration and build a local snapshot; README sections on installing from releases, running the image, verifying signatures and releasing.

## Capabilities

### New Capabilities
- `release-artifacts`: what a release contains: platforms, archives, checksums, SBOMs, signatures, the container image and its tags, and how the image runs.
- `continuous-integration`: the checks that run automatically for pushes and pull requests, and how a release is started.

### Modified Capabilities

None. The program's behaviour does not change.

## Impact

- New files: `.goreleaser.yaml`, `Dockerfile`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`.
- `mise.toml`: pinned GoReleaser, actionlint, cosign and syft; new tasks `fmt:check`, `vuln`, `lint:actions`, `release:check` and `release:snapshot`.
- `README.md`: installation, container usage, signature verification and the release flow.
- External systems: GitHub Actions, GitHub Releases, GitHub Container Registry and the Sigstore public-good instance (Fulcio, Rekor). The workflows use only the built-in `GITHUB_TOKEN`; no secrets are added.
- After the first image push, the ghcr.io package has to be made public once in the GitHub package settings.
