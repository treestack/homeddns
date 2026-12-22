# Tasks

## 1. Tooling

- [x] 1.1 Pin GoReleaser, actionlint, cosign, syft and govulncheck in `mise.toml`; add the tasks `fmt:check` (fails and names unformatted files), `vuln`, `lint:actions`, `release:check` and `release:snapshot`; verify each task runs locally and `fmt:check` fails on a deliberately unformatted file

## 2. GoReleaser and image

- [x] 2.1 Write `.goreleaser.yaml` (build, archives, checksum, SBOMs, changelog, release settings); verify with `mise run release:check` and a snapshot that the three archives contain the binary, `LICENSE` and `README.md`, the armv7 binary is an ARM 32-bit static executable, and an SBOM lists the AWS SDK
- [x] 2.2 Add the `Dockerfile` on the digest-pinned distroless base and the multi-platform image configuration with tags and OCI labels; verify with a local snapshot that images for amd64, arm64 and arm/v7 are built, and that the local-architecture image prints its version, lists both providers, runs as UID 65532 and answers on port 8053
- [x] 2.3 Configure cosign signing of the checksum file and the images; verify with `release:check` and a snapshot with signing skipped that the configuration is valid

## 3. Workflows

- [ ] 3.1 Add `.github/workflows/ci.yml` with read-only permissions running all checks through mise, actions pinned to commit SHAs; verify with `mise run lint:actions` and by running the same tasks locally
- [ ] 3.2 Add `.github/workflows/release.yml` (tag filter, test job, release job with the needed permissions, ghcr.io login, buildx); verify with `mise run lint:actions`

## 4. Docs

- [ ] 4.1 README: installation from releases, running the image, verifying checksums and signatures, and the release flow (tag, push, make the package public after the first release); verify every command and name matches the configuration

## 5. Live verification (each step only with the user's OK)

- [ ] 5.1 Push to `main` and verify the CI run passes on GitHub
- [ ] 5.2 Push the tag `v0.1.0`; verify the release has the three archives, SBOMs, `checksums.txt` and its bundle, the image has the tags `0.1.0`, `0.1` and `latest`, `cosign verify` and `verify-blob` succeed, and the pulled image runs; ask the user to make the ghcr.io package public
