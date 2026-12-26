## MODIFIED Requirements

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
