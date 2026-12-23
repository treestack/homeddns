# continuous-integration Specification

## Purpose

Defines the automatic checks for changes and how a release is started.

## Requirements

### Requirement: Checks for every change
Every push to `main` and every pull request SHALL run these checks with the toolchain versions pinned in the repository: formatting, vet, all tests, all tests with the race detector, a scan for known vulnerabilities in the code's call paths, a lint of the workflow files and their shell scripts, a check of the release configuration and a snapshot build of all release binaries. Any failure SHALL mark the run as failed.

#### Scenario: Unformatted code
- **WHEN** a pull request contains a Go file that `gofmt` would change
- **THEN** the CI run fails and names the file

#### Scenario: Failing test
- **WHEN** a pull request breaks a test
- **THEN** the CI run fails

#### Scenario: Same tools as locally
- **WHEN** a developer runs the same mise tasks locally
- **THEN** they run the same checks with the same tool versions as CI

### Requirement: No publishing from checks
CI runs for pushes and pull requests SHALL NOT publish releases, images or signatures, and SHALL only have read access to the repository.

#### Scenario: Pull request from a fork
- **WHEN** a pull request from a fork runs CI
- **THEN** it cannot write to the repository, the releases or the container registry

### Requirement: Release on tag
Pushing a tag of the form `vX.Y.Z` or `vX.Y.Z-<suffix>` SHALL run the release workflow, which publishes the GitHub release, the container image and the signatures. It SHALL use only the repository's built-in workflow token and OIDC identity, with no stored secrets.

#### Scenario: Release
- **WHEN** a maintainer pushes the tag `v0.1.0`
- **THEN** the release `v0.1.0` with its artifacts and the image `ghcr.io/treestack/homeddns:0.1.0` are published

#### Scenario: Tag on a broken commit
- **WHEN** the tagged commit fails the tests
- **THEN** nothing is published

#### Scenario: Other tags
- **WHEN** a tag like `test-1` is pushed
- **THEN** no release workflow runs

### Requirement: Dependency updates
The repository SHALL request weekly update pull requests for the pinned GitHub Actions, the container base images and the Go modules, grouped per kind, and SHALL NOT propose a version released less than seven days earlier.

#### Scenario: New base image
- **WHEN** a new digest of the distroless base image has been published for more than seven days
- **THEN** a pull request updates the digest in `Dockerfile` and `Dockerfile.addon`, and CI runs on it

### Requirement: Scheduled checks
The checks SHALL also run once a week on `main` without any change, so that newly published vulnerabilities are reported.

#### Scenario: New advisory
- **WHEN** a vulnerability in a used Go module or the Go standard library is published
- **THEN** the next weekly run fails in the vulnerability scan

### Requirement: Time limits
Every workflow job SHALL have a time limit.

#### Scenario: Hanging step
- **WHEN** a step hangs
- **THEN** the job is cancelled when its time limit runs out

### Requirement: Release build without cache
The release job SHALL NOT restore a build or tool cache, so that nothing from earlier runs ends up in published artifacts.

#### Scenario: Tag pushed
- **WHEN** the release job runs for a tag
- **THEN** it installs its tools without restoring a cache
