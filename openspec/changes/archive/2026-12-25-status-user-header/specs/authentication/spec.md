## MODIFIED Requirements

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

## ADDED Requirements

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
