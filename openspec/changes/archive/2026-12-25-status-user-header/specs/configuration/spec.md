## MODIFIED Requirements

### Requirement: Setting names and defaults
The system SHALL support these settings with these defaults: `PORT` 8053, `DNS_TTL` 60, `DOMAIN` none, `ALLOWED_HOSTNAMES` none, `TRUSTED_PROXIES` none, `STATUS_USER_HEADER` none, `ALLOW_PRIVATE_IPS` false, `CLEANUP_STALE_RECORD` false, `SSL` false, `CERTFILE` `/ssl/fullchain.pem`, `KEYFILE` `/ssl/privkey.pem`, `LOG_LEVEL` info, `LOG_FORMAT` auto, `DNS_PROVIDER` per the provider-selection rules.

#### Scenario: Minimal configuration
- **WHEN** only `AUTH_USERNAME`, `AUTH_PASSWORD` and provider credentials are set
- **THEN** the server listens on port 8053 without TLS and writes records with TTL 60
