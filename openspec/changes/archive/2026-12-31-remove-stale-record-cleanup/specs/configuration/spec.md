## MODIFIED Requirements

### Requirement: Setting names and defaults
The system SHALL support these settings with these defaults: `PORT` 8053, `DNS_TTL` 60, `DOMAIN` none, `ALLOWED_HOSTNAMES` none, `TRUSTED_PROXIES` none, `STATUS_USER_HEADER` none, `ALLOW_PRIVATE_IPS` false, `SSL` false, `CERTFILE` `/ssl/fullchain.pem`, `KEYFILE` `/ssl/privkey.pem`, `LOG_LEVEL` info, `LOG_FORMAT` auto, `DNS_PROVIDER` per the provider-selection rules.

#### Scenario: Minimal configuration
- **WHEN** only `AUTH_USERNAME`, `AUTH_PASSWORD` and provider credentials are set
- **THEN** the server listens on port 8053 without TLS and writes records with TTL 60

#### Scenario: Removed cleanup setting
- **WHEN** `CLEANUP_STALE_RECORD` is still set to `true` and an AAAA-only update succeeds while an A record exists
- **THEN** the server has started normally and the A record is left unchanged
