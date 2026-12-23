# update-api Specification

## Purpose

The HTTP interface DynDNS clients (routers, inadyn, scripts) use to update address records, including the request flow and the dyndns2-compatible response protocol.

## Requirements

### Requirement: Standard update endpoint
`GET /nic/update` SHALL update records for the hostname given in the `hostname` query parameter, with optional `myip` and `myipv6` parameters. Paths below `/nic/update/` SHALL be handled the same way.

#### Scenario: Standard update
- **WHEN** an authenticated client sends `GET /nic/update?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10`

#### Scenario: Trailing slash
- **WHEN** an authenticated client sends `GET /nic/update/?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10` and the answer is `good 198.51.0.10`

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

### Requirement: Only GET on update endpoints
The update endpoints SHALL answer any method other than GET with HTTP 405 and SHALL NOT change records.

#### Scenario: POST request
- **WHEN** a client sends `POST /nic/update?hostname=home.example.com`
- **THEN** the response is HTTP 405 and no record is changed

### Requirement: Health endpoint
`/health` SHALL answer HTTP 200 with the body `OK` for any method, without authentication and without contacting the provider.

#### Scenario: Probe without credentials
- **WHEN** a client sends `GET /health` without an `Authorization` header
- **THEN** the response is HTTP 200 with body `OK`

### Requirement: Request processing order
An update request SHALL be checked in this order, and the first failing check SHALL determine the response: authentication, method, hostname present and valid, hostname allowed, zone determinable, addresses valid. The provider SHALL only be called when all checks pass.

#### Scenario: Disallowed hostname with private address
- **WHEN** an authenticated request names a hostname outside the allowlist and sends `myip=10.0.0.1`
- **THEN** the response is `nohost`, and the provider is not called

### Requirement: Records set per address family
For each target address the record of its family SHALL be created or replaced: A for IPv4, AAAA for IPv6, with the configured TTL. A dual-stack request SHALL set both records.

#### Scenario: Dual stack
- **WHEN** a request carries `myip=198.51.0.10&myipv6=2a01:4f8::10`
- **THEN** the A record is set to `198.51.0.10` and the AAAA record to `2a01:4f8::10`

### Requirement: Provider timeout
All provider calls made for one request SHALL share a time limit of 30 seconds; exceeding it SHALL be handled as a provider error.

#### Scenario: Slow DNS service
- **WHEN** the provider does not finish within 30 seconds
- **THEN** the response is `911`

### Requirement: Response format
Responses SHALL be `text/plain` with a single line: a status word, and on the standard endpoint for `good`, `nochg` and provider-error `911`, a space and the applied addresses joined by commas, IPv4 first. The path endpoint SHALL return only the status word.

#### Scenario: Standard endpoint, dual stack
- **WHEN** a dual-stack request on `/nic/update` changes a record
- **THEN** the body is `good 198.51.0.10,2a01:4f8::10`

#### Scenario: Path endpoint
- **WHEN** a request on `/home.example.com` changes a record
- **THEN** the body is `good`

### Requirement: good and nochg
The status SHALL be `good` when at least one record was changed and `nochg` when all records already had the requested values. Both SHALL be sent with HTTP 200.

#### Scenario: Nothing changed
- **WHEN** the A record already holds the requested address
- **THEN** the response is HTTP 200 with `nochg 198.51.0.10`

### Requirement: Error statuses
The system SHALL answer `notfqdn` (HTTP 200) for a missing or invalid hostname or one whose zone cannot be determined, `nohost` (HTTP 403) for a hostname outside the allowlist, and `911` (HTTP 200) for an invalid or rejected address or a provider error.

#### Scenario: Missing hostname
- **WHEN** an authenticated client sends `GET /nic/update` without `hostname`
- **THEN** the response is HTTP 200 with `notfqdn`

#### Scenario: Root path
- **WHEN** an authenticated client sends `GET /`
- **THEN** the response is HTTP 200 with `notfqdn`

#### Scenario: Provider failure
- **WHEN** the provider returns an error while setting `198.51.0.10`
- **THEN** the response is HTTP 200 with `911 198.51.0.10`

### Requirement: Partial dual-stack failure
If one record of a dual-stack request was changed and the other fails, the response SHALL be `911` and the log SHALL state which record was changed and which failed. Changed records SHALL NOT be rolled back.

#### Scenario: AAAA fails after A succeeded
- **WHEN** the A record is changed and setting the AAAA record fails
- **THEN** the response is `911 198.51.0.10,2a01:4f8::10` and the log names the changed A record and the failed AAAA record
