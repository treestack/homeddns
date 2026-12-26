## ADDED Requirements

### Requirement: Classified failures
The provider SHALL mark API answers with HTTP status 401 or 403 as `credentials_rejected`, with 429 as `rate_limited`, and finding no zone for the hostname as `zone_not_found`.

#### Scenario: Token without permission
- **WHEN** the Cloudflare API answers with HTTP 403
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: Rate limit
- **WHEN** the Cloudflare API answers with HTTP 429
- **THEN** the failure is marked `rate_limited`

#### Scenario: No zone
- **WHEN** no Cloudflare zone matches the hostname
- **THEN** the failure is marked `zone_not_found`
