# Proposal

## Why

Every dependency is pinned: GitHub Actions to commit SHAs, the distroless base images to digests, Go modules in `go.sum`. That makes builds reproducible, but nothing updates the pins, so security fixes never arrive on their own. Vulnerabilities published between changes also go unnoticed, because CI only runs on pushes and pull requests. The workflow linter `actionlint` is deprecated in favour of its maintained fork `arbitre`, which also finds two real problems: jobs without a time limit, and a release job that restores a build cache into published artifacts.

## What Changes

- Dependabot opens weekly, grouped pull requests for GitHub Actions, the base images and Go modules, skipping releases younger than seven days. CI checks each of them like any other pull request.
- CI also runs weekly on `main`, so the vulnerability scan reports new advisories, including ones that need a Go update, which stays a manual change in `mise.toml`.
- `arbitre` with `shellcheck` replaces `actionlint` as the workflow linter.
- Every workflow job gets a time limit; the release job builds without a restored cache.
- `Dockerfile.addon` names its base image in each `FROM` line, so Dependabot can update it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `continuous-integration`: new requirements "Dependency updates", "Scheduled checks", "Time limits" and "Release build without cache"; "Checks for every change" lints the workflows' shell scripts too.

## Impact

- Files: `.github/dependabot.yml` (new), `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `mise.toml`, `Dockerfile.addon`, README.
- No change to the server, the images' contents or the release artifacts.
