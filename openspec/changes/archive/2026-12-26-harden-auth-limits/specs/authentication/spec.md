## MODIFIED Requirements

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

### Requirement: Bounded limiter state
The failure state SHALL be kept in memory only and hold at most 4096 clients. When it is full, a new client SHALL replace the client whose window started first. Expired entries SHALL be discarded at most once per minute, so the work per failed login does not grow with the number of clients.

#### Scenario: Many distinct addresses
- **WHEN** failures arrive from more than 1024 distinct addresses over more than 15 minutes
- **THEN** entries whose window has expired are removed

#### Scenario: Cap reached
- **WHEN** failures arrive from 5000 distinct clients within one window
- **THEN** at most 4096 clients are tracked, and the most recent client's failure is counted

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
