# Spec Delta

## MODIFIED Requirements

### Requirement: Path update endpoint
`GET /<hostname>` SHALL update records for the URL-decoded path as hostname. Every path except `/health`, `/status`, `/nic/update` and paths below `/nic/update/` SHALL be handled this way. Query parameters `myip` and `myipv6` SHALL be honoured as on the standard endpoint.

#### Scenario: UniFi style request
- **WHEN** an authenticated client sends `GET /home.example.com`
- **THEN** the records of `home.example.com` are updated with the client's address

#### Scenario: Encoded wildcard
- **WHEN** an authenticated client sends `GET /%2A.example.com`
- **THEN** the records of `*.example.com` are updated

#### Scenario: Status page is not a hostname
- **WHEN** an authenticated client sends `GET /status`
- **THEN** the status page is served and the provider is not called
