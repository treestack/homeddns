## ADDED Requirements

### Requirement: Version on the status page
The status page SHALL show the version of the running server, the same value `homeddns version` prints. The version SHALL NOT appear on `/health` or on responses to unauthenticated requests.

#### Scenario: Version shown
- **WHEN** a server built as version `0.6.1` serves `GET /status` to an authenticated client
- **THEN** the page contains `Version 0.6.1`

#### Scenario: Not on the health endpoint
- **WHEN** a client sends `GET /health`
- **THEN** the response body is `OK` and contains no version
