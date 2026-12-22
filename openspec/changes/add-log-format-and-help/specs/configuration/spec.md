# Spec Delta

## MODIFIED Requirements

### Requirement: Setting names and defaults
The system SHALL support these settings with these defaults: `PORT` 8053, `DNS_TTL` 60, `DOMAIN` none, `ALLOWED_HOSTNAMES` none, `TRUSTED_PROXIES` none, `ALLOW_PRIVATE_IPS` false, `CLEANUP_STALE_RECORD` false, `SSL` false, `CERTFILE` `/ssl/fullchain.pem`, `KEYFILE` `/ssl/privkey.pem`, `LOG_LEVEL` info, `LOG_FORMAT` auto, `DNS_PROVIDER` per the provider-selection rules.

#### Scenario: Minimal configuration
- **WHEN** only `AUTH_USERNAME`, `AUTH_PASSWORD` and provider credentials are set
- **THEN** the server listens on port 8053 without TLS and writes records with TTL 60

### Requirement: Configuration summary
After loading, the system SHALL log the provider, domain, port, TTL and TLS state at info level, and SHALL NOT log any secret value. The port SHALL be the one the server uses, including a `--port` flag.

#### Scenario: Startup log
- **WHEN** the server starts
- **THEN** one info line names provider, domain, port, TTL and TLS state, and no password or API key appears in the log

#### Scenario: Port flag in the summary
- **WHEN** the server starts with `--port 18053` and `PORT` is not set
- **THEN** the summary line names port 18053
