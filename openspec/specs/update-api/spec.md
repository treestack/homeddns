# update-api Specification

## Purpose

The HTTP interface DynDNS clients (routers, inadyn, scripts) use to update address records, including the request flow and the dyndns2-compatible response protocol.

## Requirements

### Requirement: Standard update endpoint
`GET /nic/update` SHALL update records for the hostname given in the `hostname` query parameter, with optional `myip` and `myipv6` parameters. Paths below `/nic/update/` SHALL be handled the same way. Paths that belong to no endpoint SHALL be answered with HTTP 404 without calling the provider.

#### Scenario: Standard update
- **WHEN** an authenticated client sends `GET /nic/update?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10`

#### Scenario: Trailing slash
- **WHEN** an authenticated client sends `GET /nic/update/?hostname=home.example.com&myip=198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10` and the answer is `good 198.51.0.10`

#### Scenario: Hostname as path
- **WHEN** an authenticated client sends `GET /home.example.com`
- **THEN** the response is HTTP 404 and the provider is not called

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
An update request SHALL be checked in this order, and the first failing check SHALL determine the response: authentication, method, parameters well-formed, hostname present and valid, hostname allowed, zone determinable, addresses valid. The provider SHALL only be called when all checks pass.

#### Scenario: Disallowed hostname with private address
- **WHEN** an authenticated request names a hostname outside the allowlist and sends `myip=10.0.0.1`
- **THEN** the response is `nohost`, and the provider is not called

#### Scenario: Malformed query with invalid hostname
- **WHEN** an authenticated request sends `hostname=invalid&myip=%zz`
- **THEN** the response is `911`, and the provider is not called

### Requirement: Records set per address family
For each target address the record of its family SHALL be created or replaced: A for IPv4, AAAA for IPv6, with the configured TTL. A dual-stack request SHALL set both records. A record of a family the request does not carry SHALL be left unchanged; the system SHALL NOT delete it.

#### Scenario: Dual stack
- **WHEN** a request carries `myip=198.51.0.10&myipv6=2a01:4f8::10`
- **THEN** the A record is set to `198.51.0.10` and the AAAA record to `2a01:4f8::10`

#### Scenario: Single family keeps the other record
- **WHEN** an A record `198.51.0.10` exists and a request carries only `myipv6=2a01:4f8::10`
- **THEN** the AAAA record is set to `2a01:4f8::10` and the A record still holds `198.51.0.10`

### Requirement: Provider timeout
All provider calls made for one request SHALL share a time limit of 30 seconds; exceeding it SHALL be handled as a provider error.

#### Scenario: Slow DNS service
- **WHEN** the provider does not finish within 30 seconds
- **THEN** the response is `911`

### Requirement: Response format
Responses SHALL be `text/plain` with a single line: a status word, and for `good`, `nochg` and provider-error `911`, a space and the applied addresses joined by commas, IPv4 first.

#### Scenario: Dual stack
- **WHEN** a dual-stack request on `/nic/update` changes a record
- **THEN** the body is `good 198.51.0.10,2a01:4f8::10`

### Requirement: good and nochg
The status SHALL be `good` when at least one record was changed and `nochg` when all records already had the requested values. Both SHALL be sent with HTTP 200.

#### Scenario: Nothing changed
- **WHEN** the A record already holds the requested address
- **THEN** the response is HTTP 200 with `nochg 198.51.0.10`

### Requirement: Error statuses
The system SHALL answer `notfqdn` (HTTP 200) for a missing or invalid hostname or one whose zone cannot be determined, `nohost` (HTTP 403) for a hostname outside the allowlist, and `911` (HTTP 200) for malformed or repeated parameters, an invalid or rejected address, or a provider error.

#### Scenario: Missing hostname
- **WHEN** an authenticated client sends `GET /nic/update` without `hostname`
- **THEN** the response is HTTP 200 with `notfqdn`

#### Scenario: Provider failure
- **WHEN** the provider returns an error while setting `198.51.0.10`
- **THEN** the response is HTTP 200 with `911 198.51.0.10`

### Requirement: Partial dual-stack failure
If one record of a dual-stack request was changed and the other fails, the response SHALL be `911` and the log SHALL state which record was changed and which failed. Changed records SHALL NOT be rolled back.

#### Scenario: AAAA fails after A succeeded
- **WHEN** the A record is changed and setting the AAAA record fails
- **THEN** the response is `911 198.51.0.10,2a01:4f8::10` and the log names the changed A record and the failed AAAA record

### Requirement: Well-formed update parameters
An update request SHALL be answered with `911`, without calling the provider and without an entry in the status history, if its query string cannot be decoded or if it repeats `hostname`, `myip` or `myipv6`. A parameter with an empty value, such as `myip=`, SHALL count as absent.

#### Scenario: Undecodable address
- **WHEN** an authenticated client sends `GET /nic/update?hostname=home.example.com&myip=%zz`
- **THEN** the response is `911` and the provider is not called

#### Scenario: Undecodable second address
- **WHEN** a request carries `myip=198.51.0.10&myipv6=%zz`
- **THEN** the response is `911` and no record is changed

#### Scenario: Repeated address
- **WHEN** a request carries `myip=198.51.0.10&myip=198.51.0.20`
- **THEN** the response is `911` and no record is changed

#### Scenario: Empty address
- **WHEN** a client connecting from `198.51.0.99` sends `myip=` with `hostname=home.example.com`
- **THEN** the A record is set to `198.51.0.99`

### Requirement: Updates of one hostname serialised
Updates of the same hostname SHALL reach the provider one after another, never concurrently. Updates of different hostnames SHALL NOT wait for each other. Waiting SHALL count against the request's 30-second time limit; an update whose limit runs out while waiting SHALL send nothing, answer `911` and be recorded as `timeout`.

#### Scenario: Router retries while the first request runs
- **WHEN** two requests set the A record of `home.example.com` at the same time and no record exists yet
- **THEN** the second reaches the provider only after the first finished, and exactly one A record exists afterwards

#### Scenario: Different hostnames
- **WHEN** an update of `home.example.com` is waiting for a slow provider call
- **THEN** an update of `office.example.com` is processed without waiting for it

#### Scenario: Waiting past the time limit
- **WHEN** an update of `home.example.com` waits while another update of `home.example.com` is stuck, and its 30-second limit runs out
- **THEN** it answers `911`, sends nothing to the provider and is recorded with the reason `timeout`
