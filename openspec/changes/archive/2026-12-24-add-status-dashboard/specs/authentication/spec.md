# Spec Delta

## MODIFIED Requirements

### Requirement: Basic authentication on update endpoints
Every request to an update endpoint or to `/status` SHALL carry HTTP Basic credentials equal to `AUTH_USERNAME` and `AUTH_PASSWORD`. Missing, malformed or wrong credentials SHALL be answered with HTTP 401 and the header `WWW-Authenticate: Basic realm="DynDNS"`, without contacting the provider.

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
- **WHEN** a request to `/status` carries no credentials
- **THEN** the response is HTTP 401 with the `WWW-Authenticate` header
