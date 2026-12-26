## ADDED Requirements

### Requirement: Health command
`homeddns health` SHALL request `/health` from the server on the local host, at the port from `--port` or `PORT` (default 8053), over HTTPS when `SSL` is true and HTTP otherwise, with a timeout of 5 seconds. It SHALL exit with status 0 if the answer is HTTP 200 and 1 otherwise, printing the reason to stderr. It SHALL NOT need credentials or provider settings.

#### Scenario: Server up
- **WHEN** the server listens on port 8053 and `homeddns health` runs with `PORT` unset
- **THEN** the command exits with status 0

#### Scenario: Server down
- **WHEN** nothing listens on the port
- **THEN** the command exits with status 1 and prints the reason to stderr

#### Scenario: TLS with a public certificate
- **WHEN** `SSL` is true and the server presents a certificate for `dyndns.example.com`
- **THEN** `homeddns health` connects to the local host over HTTPS without failing on the certificate's name, and exits with status 0

#### Scenario: No settings needed
- **WHEN** neither credentials nor `DNS_PROVIDER` are set and the server is up
- **THEN** the command exits with status 0
