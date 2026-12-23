# Spec Delta

## MODIFIED Requirements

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
