## ADDED Requirements

### Requirement: Updates of one hostname serialised
Updates of the same hostname SHALL reach the provider one after another, never concurrently. Updates of different hostnames SHALL NOT wait for each other. Waiting SHALL count against the request's 30-second time limit; an update whose limit runs out while waiting SHALL send nothing, answer `911` and be recorded as `timeout`.

#### Scenario: Router retries while the first request runs
- **WHEN** two requests set the A record of `home.example.com` at the same time and no record exists yet
- **THEN** the second reaches the provider only after the first finished, and exactly one A record exists afterwards

#### Scenario: Different hostnames
- **WHEN** an update of `home.example.com` is waiting for a slow provider call
- **THEN** an update of `office.example.com` is processed without waiting for it

#### Scenario: Waiting past the time limit
- **WHEN** an update of `home.example.com` waits while another update of `home.example.com` is stuck, and its 30-second limit runs out
- **THEN** it answers `911`, sends nothing to the provider and is recorded with the reason `timeout`

## MODIFIED Requirements

### Requirement: Records set per address family
For each target address the record of its family SHALL be created or replaced: A for IPv4, AAAA for IPv6, with the configured TTL. A dual-stack request SHALL set both records. A record of a family the request does not carry SHALL be left unchanged; the system SHALL NOT delete it.

#### Scenario: Dual stack
- **WHEN** a request carries `myip=198.51.0.10&myipv6=2a01:4f8::10`
- **THEN** the A record is set to `198.51.0.10` and the AAAA record to `2a01:4f8::10`

#### Scenario: Single family keeps the other record
- **WHEN** an A record `198.51.0.10` exists and a request carries only `myipv6=2a01:4f8::10`
- **THEN** the AAAA record is set to `2a01:4f8::10` and the A record still holds `198.51.0.10`
