# release-artifacts Specification

## Purpose

Defines what a published HomeDDNS release contains and how its container image behaves.

## Requirements

### Requirement: Release binaries
Each release SHALL provide static binaries for Linux amd64, arm64 and armv7, each packed in a `tar.gz` archive named `homeddns_<version>_linux_<arch>.tar.gz` together with `LICENSE` and `README.md`. The binaries SHALL report the release version without the leading `v`.

#### Scenario: Raspberry Pi 32-bit
- **WHEN** a user downloads `homeddns_0.1.0_linux_armv7.tar.gz` from the release `v0.1.0` and runs `homeddns version` on an ARMv7 device
- **THEN** it prints `0.1.0`

#### Scenario: No system libraries needed
- **WHEN** a release binary runs on a Linux system without a C library
- **THEN** it starts normally

### Requirement: Checksums
Each release SHALL include a `checksums.txt` file with the SHA-256 checksum of every archive and SBOM.

#### Scenario: Verify a download
- **WHEN** a user runs `sha256sum --check --ignore-missing checksums.txt` next to a downloaded archive
- **THEN** the check passes

### Requirement: Software bill of materials
Each archive SHALL have an SBOM in SPDX JSON format attached to the release, listing the Go modules compiled into the binary.

#### Scenario: AWS SDK listed
- **WHEN** a user reads the SBOM of an archive
- **THEN** it lists the AWS SDK for Go modules and their versions

### Requirement: Signed releases
The checksum file and the container image SHALL be signed with a keyless cosign signature whose certificate identity is the release workflow of `github.com/treestack/homeddns`. The signature bundle for the checksum file SHALL be attached to the release.

#### Scenario: Verify the checksum file
- **WHEN** a user runs `cosign verify-blob` on `checksums.txt` with its bundle, the repository's release workflow as identity and `https://token.actions.githubusercontent.com` as issuer
- **THEN** the verification succeeds

#### Scenario: Verify the image
- **WHEN** a user runs `cosign verify` on `ghcr.io/treestack/homeddns:0.1.0` with the same identity and issuer
- **THEN** the verification succeeds

### Requirement: Container image
Each release SHALL publish a multi-architecture image `ghcr.io/treestack/homeddns` for linux/amd64, linux/arm64 and linux/arm/v7, containing only the binary on a minimal base with CA certificates. The image SHALL run as a non-root user, start the server by default, expose port 8053 and carry OCI labels for the source repository, version, revision and licence.

#### Scenario: Run the server
- **WHEN** a user runs the image with `AUTH_USERNAME`, `AUTH_PASSWORD`, `DOMAIN` and provider settings in the environment and port 8053 published
- **THEN** the server answers DynDNS updates on that port

#### Scenario: Run a command
- **WHEN** a user runs the image with the arguments `--list-providers`
- **THEN** it prints `aws_route53`, `cloudflare` and `netcup_ccp` and exits

#### Scenario: Non-root user
- **WHEN** the image runs without a user override
- **THEN** the process does not run as root

#### Scenario: HTTPS to providers
- **WHEN** the container calls the netcup or AWS API
- **THEN** the providers' TLS certificates are verified against the CA certificates in the image

### Requirement: Image tags
A release `vX.Y.Z` SHALL tag the image `X.Y.Z`, `X.Y` and `latest`. A pre-release (a version with a suffix such as `-rc.1`) SHALL only be tagged with its full version.

#### Scenario: Stable release
- **WHEN** `v0.2.1` is released
- **THEN** the image is available as `0.2.1`, `0.2` and `latest`

#### Scenario: Pre-release
- **WHEN** `v0.3.0-rc.1` is released
- **THEN** the image is available as `0.3.0-rc.1`, and `latest` and `0.3` are unchanged

### Requirement: Release notes
Each GitHub release SHALL contain a changelog of the commits since the previous release, grouped into features, fixes and other changes, without documentation, test and chore commits. A pre-release SHALL be marked as pre-release on GitHub.

#### Scenario: First release
- **WHEN** `v0.1.0` is published
- **THEN** its release notes list the feature and fix commits up to that tag

### Requirement: Add-on image release
Each release SHALL also publish `ghcr.io/treestack/homeddns-addon` for linux/amd64 and linux/arm64, with the same tag rules and the same keyless cosign signature as the main image.

#### Scenario: Verify the add-on image
- **WHEN** a user runs `cosign verify` on `ghcr.io/treestack/homeddns-addon:0.2.0` with the release workflow identity and the GitHub OIDC issuer
- **THEN** the verification succeeds

### Requirement: Container health check
The release container image SHALL declare a Docker health check that runs `homeddns health`. The Home Assistant add-on image needs none.

#### Scenario: Docker reports health
- **WHEN** a user runs the release image with valid settings and the server has started
- **THEN** `docker ps` shows the container as healthy
