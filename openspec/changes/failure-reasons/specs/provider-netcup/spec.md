## ADDED Requirements

### Requirement: Classified failures
The provider SHALL mark a rejected login as `credentials_rejected` and an API answer with status code 4013 as `rate_limited`.

#### Scenario: Wrong API key
- **WHEN** the netcup API rejects the login
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: Rate limit
- **WHEN** the netcup API answers a call with status code 4013
- **THEN** the failure is marked `rate_limited`
