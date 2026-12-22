# continuous-integration Specification

## Purpose

Defines the automatic checks for changes and how a release is started.

## Requirements

### Requirement: Checks for every change
Every push to `main` and every pull request SHALL run these checks with the toolchain versions pinned in the repository: formatting, vet, all tests, all tests with the race detector, a scan for known vulnerabilities in the code's call paths, a lint of the workflow files, a check of the release configuration and a snapshot build of all release binaries. Any failure SHALL mark the run as failed.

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
