# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
