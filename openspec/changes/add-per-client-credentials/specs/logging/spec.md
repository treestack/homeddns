# Spec Delta

## MODIFIED Requirements

### Requirement: Update outcomes logged
Each successful update SHALL be logged at info level with client, hostname and addresses, each `nochg` at info level, rejected hostnames and addresses at warn level, and provider errors at error level. Every one of these lines SHALL name the authenticated client.

#### Scenario: Successful update
- **WHEN** `home.example.com` is updated to `198.51.0.10`
- **THEN** an info line names `home.example.com` and `198.51.0.10`

#### Scenario: Client named
- **WHEN** client `office` updates `office.example.com`
- **THEN** the log line names client `office`
