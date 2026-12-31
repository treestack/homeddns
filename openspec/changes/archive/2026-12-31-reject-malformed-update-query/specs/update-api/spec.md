## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Request processing order
An update request SHALL be checked in this order, and the first failing check SHALL determine the response: authentication, method, parameters well-formed, hostname present and valid, hostname allowed, zone determinable, addresses valid. The provider SHALL only be called when all checks pass.

#### Scenario: Disallowed hostname with private address
- **WHEN** an authenticated request names a hostname outside the allowlist and sends `myip=10.0.0.1`
- **THEN** the response is `nohost`, and the provider is not called

#### Scenario: Malformed query with invalid hostname
- **WHEN** an authenticated request sends `hostname=invalid&myip=%zz`
- **THEN** the response is `911`, and the provider is not called

### Requirement: Error statuses
The system SHALL answer `notfqdn` (HTTP 200) for a missing or invalid hostname or one whose zone cannot be determined, `nohost` (HTTP 403) for a hostname outside the allowlist, and `911` (HTTP 200) for malformed or repeated parameters, an invalid or rejected address, or a provider error.

#### Scenario: Missing hostname
- **WHEN** an authenticated client sends `GET /nic/update` without `hostname`
- **THEN** the response is HTTP 200 with `notfqdn`

#### Scenario: Provider failure
- **WHEN** the provider returns an error while setting `198.51.0.10`
- **THEN** the response is HTTP 200 with `911 198.51.0.10`
