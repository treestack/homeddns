# authentication Specification

## Purpose

Protects the update endpoints with HTTP Basic Authentication and slows down password guessing by limiting failed logins per client.

## Requirements

### Requirement: Basic authentication on update endpoints
Every request to an update endpoint, to `/status` or to `/metrics` SHALL carry HTTP Basic credentials equal to `AUTH_USERNAME` and `AUTH_PASSWORD`, except a `/status` request authenticated by a proxy user header. Missing, malformed or wrong credentials SHALL be answered with HTTP 401 and the header `WWW-Authenticate: Basic realm="DynDNS"`, without contacting the provider.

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

#### Scenario: Metrics without credentials
- **WHEN** a request to `/metrics` carries no credentials, even with a proxy user header from a trusted proxy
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
Failed logins SHALL be counted per client, determined as in the client-address capability: an IPv4 client by its address, an IPv6 client by its /64 network. After 10 failures within a fixed 15-minute window, further requests from that client SHALL be answered with HTTP 429 and `Retry-After: 900`, even with correct credentials, until the window ends.

#### Scenario: Eleventh attempt
- **WHEN** an address sent 10 wrong passwords within 5 minutes and then sends correct credentials
- **THEN** the response is HTTP 429 with `Retry-After: 900`

#### Scenario: Window expired
- **WHEN** 15 minutes have passed since the first of the 10 failures
- **THEN** a request with correct credentials is processed

#### Scenario: Behind a trusted proxy
- **WHEN** requests arrive through a trusted proxy for two different clients and one of them fails 10 times
- **THEN** only that client is blocked

#### Scenario: Rotating IPv6 addresses
- **WHEN** 10 wrong passwords arrive from 10 different addresses in `2a01:4f8:1:2::/64` within 5 minutes, and then `2a01:4f8:1:2::99` sends correct credentials
- **THEN** the response is HTTP 429 with `Retry-After: 900`

#### Scenario: Neighbouring IPv6 network
- **WHEN** `2a01:4f8:1:2::/64` is blocked and `2a01:4f8:1:3::1` sends correct credentials
- **THEN** the request is processed

#### Scenario: IPv4 addresses counted separately
- **WHEN** 10 wrong passwords arrive from `198.51.0.10` and then `198.51.0.11` sends correct credentials
- **THEN** the request is processed

### Requirement: Success resets the counter
A successful login SHALL reset the failure count of that client address.

#### Scenario: Reset
- **WHEN** an address fails 9 times, then logs in successfully, then fails once more
- **THEN** the next request with correct credentials is processed

### Requirement: Bounded limiter state
The failure state SHALL be kept in memory only and hold at most 4096 clients. When it is full, a new client SHALL replace the client whose window started first. Expired entries SHALL be discarded at most once per minute, so the work per failed login does not grow with the number of clients.

#### Scenario: Many distinct addresses
- **WHEN** failures arrive from more than 1024 distinct addresses over more than 15 minutes
- **THEN** entries whose window has expired are removed

#### Scenario: Cap reached
- **WHEN** failures arrive from 5000 distinct clients within one window
- **THEN** at most 4096 clients are tracked, and the most recent client's failure is counted

### Requirement: Failed logins logged
Each failed login and each blocked request SHALL be logged as a warning with the client address, without the supplied credentials.

#### Scenario: Wrong password logged
- **WHEN** a login fails
- **THEN** a warning with the client address is logged and the supplied password does not appear in the log

### Requirement: Proxy user header on the status page
When `STATUS_USER_HEADER` is set, a request whose path is sent literally as `/status` (no percent-encoding), whose TCP peer is a trusted proxy, and that carries a value in that header that is not empty after trimming whitespace SHALL be authenticated without Basic credentials. The authenticated user SHALL be logged at debug level. Otherwise the request SHALL be authenticated with Basic credentials.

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

#### Scenario: Percent-encoded path
- **WHEN** `STATUS_USER_HEADER` is `Remote-User` and a request to `/%73tatus` from a trusted proxy carries `Remote-User: alice` and no credentials
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header

#### Scenario: Percent-encoded path with credentials
- **WHEN** `STATUS_USER_HEADER` is `Remote-User` and a request to `/%73tatus` carries the configured username and password
- **THEN** the response is HTTP 200 with the status page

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
