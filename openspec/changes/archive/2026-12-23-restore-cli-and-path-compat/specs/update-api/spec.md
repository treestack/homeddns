# Spec Delta

## MODIFIED Requirements

### Requirement: Standard update endpoint
`GET /nic/update` SHALL update records for the hostname given in the `hostname` query parameter, with optional `myip` and `myipv6` parameters. Paths below `/nic/update/` SHALL be handled the same way.

#### Scenario: Standard update
- **WHEN** an authenticated client sends `GET /nic/update?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10`

#### Scenario: Trailing slash
- **WHEN** an authenticated client sends `GET /nic/update/?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10` and the answer is `good 198.51.0.10`

### Requirement: Path update endpoint
`GET /<hostname>` SHALL update records for the URL-decoded path as hostname. Every path except `/health`, `/nic/update` and paths below `/nic/update/` SHALL be handled this way. Query parameters `myip` and `myipv6` SHALL be honoured as on the standard endpoint.

#### Scenario: UniFi style request
- **WHEN** an authenticated client sends `GET /home.example.com`
- **THEN** the records of `home.example.com` are updated with the client's address

#### Scenario: Encoded wildcard
- **WHEN** an authenticated client sends `GET /%2A.example.com`
- **THEN** the records of `*.example.com` are updated
