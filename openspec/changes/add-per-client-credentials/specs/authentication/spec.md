# Spec Delta

## MODIFIED Requirements

### Requirement: Basic authentication on update endpoints
Every request to an update endpoint SHALL carry HTTP Basic credentials of a configured client. Missing, malformed or wrong credentials SHALL be answered with HTTP 401 and the header `WWW-Authenticate: Basic realm="DynDNS"`, without contacting the provider.

#### Scenario: Correct credentials
- **WHEN** a request carries the configured username and password
- **THEN** the request is processed

#### Scenario: Wrong password
- **WHEN** a request carries the configured username and a different password
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

#### Scenario: Malformed header
- **WHEN** the `Authorization` header is `Basic not-base64!`
- **THEN** the response is HTTP 401

#### Scenario: Health endpoint
- **WHEN** a request to `/health` carries no credentials
- **THEN** the response is HTTP 200

#### Scenario: Second client
- **WHEN** the clients `home` and `office` are configured and a request carries the credentials of `office`
- **THEN** the request is processed as client `office`

### Requirement: Plain-text password
`AUTH_PASSWORD` and the passwords of Home Assistant `clients` SHALL be compared as plain text; no hash formats SHALL be interpreted in them.

#### Scenario: Hash-looking password
- **WHEN** `AUTH_PASSWORD` is `$2y$10$abc` and the client sends `$2y$10$abc`
- **THEN** the request is authenticated

### Requirement: Timing-safe comparison
The comparison SHALL take the same time regardless of how many characters match and of the credential lengths, and SHALL always evaluate a password. A request with an unknown username SHALL be checked against a fixed bcrypt hash, so that its response time does not reveal whether the username exists.

#### Scenario: Wrong username
- **WHEN** a request carries a wrong username and the correct password
- **THEN** the response is HTTP 401, and the password comparison was still performed

## ADDED Requirements

### Requirement: Hashed passwords
Passwords of clients from `CLIENTS_FILE` SHALL be bcrypt hashes (`$2a$`, `$2b$` or `$2y$`) and SHALL be verified with bcrypt. A hash with a cost below 10 SHALL be accepted with a warning at startup naming the client.

#### Scenario: Correct password for a hash
- **WHEN** the file client `office` has the bcrypt hash of `s3cret` and a request sends `office` and `s3cret`
- **THEN** the request is authenticated

### Requirement: Limited hash checks
At most 4 bcrypt checks SHALL run at the same time; further requests SHALL wait for a free slot and fail with HTTP 401 if their time limit runs out while waiting.

#### Scenario: Burst of wrong passwords
- **WHEN** 50 requests with wrong passwords for a file client arrive at once from different addresses
- **THEN** never more than 4 bcrypt checks run at the same time
