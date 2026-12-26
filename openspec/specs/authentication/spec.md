# authentication Specification

## Purpose

Protects the update endpoints with HTTP Basic Authentication and slows down password guessing by limiting failed logins per client.

## Requirements

### Requirement: Basic authentication on update endpoints
Every request to an update endpoint or to `/status` SHALL carry HTTP Basic credentials equal to `AUTH_USERNAME` and `AUTH_PASSWORD`, except a `/status` request authenticated by a proxy user header. Missing, malformed or wrong credentials SHALL be answered with HTTP 401 and the header `WWW-Authenticate: Basic realm="DynDNS"`, without contacting the provider.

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

#### Scenario: Status page without credentials
- **WHEN** a request to `/status` carries no credentials and no proxy user header
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

### Requirement: Plain-text password
`AUTH_PASSWORD` SHALL be compared as plain text; no hash formats SHALL be interpreted.

#### Scenario: Hash-looking password
- **WHEN** `AUTH_PASSWORD` is `$2y$10$abc` and the client sends `$2y$10$abc`
- **THEN** the request is authenticated

### Requirement: Timing-safe comparison
The comparison SHALL take the same time regardless of how many characters match and of the credential lengths, and SHALL always evaluate both username and password.

#### Scenario: Wrong username
- **WHEN** a request carries a wrong username and the correct password
- **THEN** the response is HTTP 401, and the password comparison was still performed

### Requirement: Failed-login limit
Failed logins SHALL be counted per client address, determined as in the client-address capability. After 10 failures within a fixed 15-minute window, further requests from that address SHALL be answered with HTTP 429 and `Retry-After: 900`, even with correct credentials, until the window ends.

#### Scenario: Eleventh attempt
- **WHEN** an address sent 10 wrong passwords within 5 minutes and then sends correct credentials
- **THEN** the response is HTTP 429 with `Retry-After: 900`

#### Scenario: Window expired
- **WHEN** 15 minutes have passed since the first of the 10 failures
- **THEN** a request with correct credentials is processed

#### Scenario: Behind a trusted proxy
- **WHEN** requests arrive through a trusted proxy for two different clients and one of them fails 10 times
- **THEN** only that client is blocked

### Requirement: Success resets the counter
A successful login SHALL reset the failure count of that client address.

#### Scenario: Reset
- **WHEN** an address fails 9 times, then logs in successfully, then fails once more
- **THEN** the next request with correct credentials is processed

### Requirement: Bounded limiter state
The failure state SHALL be kept in memory only and SHALL discard expired entries so that it does not grow without bound.

#### Scenario: Many distinct addresses
- **WHEN** failures arrive from more than 1024 distinct addresses over more than 15 minutes
- **THEN** entries whose window has expired are removed

### Requirement: Failed logins logged
Each failed login and each blocked request SHALL be logged as a warning with the client address, without the supplied credentials.

#### Scenario: Wrong password logged
- **WHEN** a login fails
- **THEN** a warning with the client address is logged and the supplied password does not appear in the log

### Requirement: Proxy user header on the status page
When `STATUS_USER_HEADER` is set, a request to `/status` whose TCP peer is a trusted proxy and that carries a value in that header that is not empty after trimming whitespace SHALL be authenticated without Basic credentials. The authenticated user SHALL be logged at debug level. Otherwise the request SHALL be authenticated with Basic credentials.

#### Scenario: Header from a trusted proxy
- **WHEN** `STATUS_USER_HEADER` is `Remote-User`, `TRUSTED_PROXIES` is `10.0.0.0/8`, and a request to `/status` from peer `10.0.0.2` carries `Remote-User: alice` and no credentials
- **THEN** the response is HTTP 200

#### Scenario: Header from an untrusted peer
- **WHEN** `STATUS_USER_HEADER` is `Remote-User`, `TRUSTED_PROXIES` is `10.0.0.0/8`, and a request to `/status` from peer `203.0.0.5` carries `Remote-User: alice` and no credentials
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

#### Scenario: Empty header value
- **WHEN** `STATUS_USER_HEADER` is `Remote-User` and a request to `/status` from a trusted proxy carries `Remote-User:  ` and no credentials
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

#### Scenario: Setting unset
- **WHEN** `STATUS_USER_HEADER` is not set and a request to `/status` from a trusted proxy carries `Remote-User: alice` and no credentials
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

#### Scenario: Basic credentials still accepted
- **WHEN** `STATUS_USER_HEADER` is `Remote-User` and a request to `/status` without that header carries the configured username and password
- **THEN** the response is HTTP 200

### Requirement: No proxy user header on update endpoints
The proxy user header SHALL NOT authenticate requests to update endpoints, whatever the peer.

#### Scenario: Header on the update endpoint
- **WHEN** `STATUS_USER_HEADER` is `Remote-User` and a request to `/nic/update` from a trusted proxy carries `Remote-User: alice` and no credentials
- **THEN** the response is HTTP 401 and the provider is not contacted

### Requirement: Failed-login limit applies to the status page
A client over the failed-login limit SHALL be answered with HTTP 429 on `/status` even when it carries a valid proxy user header. Requests authenticated by the header SHALL NOT reset the client's failure count.

#### Scenario: Blocked client with header
- **WHEN** a client behind a trusted proxy sent 10 wrong passwords within 5 minutes and then requests `/status` with a valid proxy user header
- **THEN** the response is HTTP 429 with `Retry-After: 900`

### Requirement: Status user header validation
`STATUS_USER_HEADER` SHALL be an HTTP header name made of letters, digits and `-`, compared case-insensitively. Any other non-empty value SHALL fail startup with an error naming the setting.

#### Scenario: Invalid header name
- **WHEN** `STATUS_USER_HEADER` is `Remote User`
- **THEN** startup fails with an error naming `STATUS_USER_HEADER`

#### Scenario: Lower-case header name
- **WHEN** `STATUS_USER_HEADER` is `remote-user` and a trusted proxy sends `Remote-User: alice` to `/status`
- **THEN** the response is HTTP 200
