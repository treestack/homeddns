## MODIFIED Requirements

### Requirement: Records set per address family
For each target address the record of its family SHALL be created or replaced: A for IPv4, AAAA for IPv6, with the configured TTL. A dual-stack request SHALL set both records. A record of a family the request does not carry SHALL be left unchanged; the system SHALL NOT delete records.

#### Scenario: Dual stack
- **WHEN** a request carries `myip=198.51.0.10&myipv6=2a01:4f8::10`
- **THEN** the A record is set to `198.51.0.10` and the AAAA record to `2a01:4f8::10`

#### Scenario: Single family keeps the other record
- **WHEN** an A record `198.51.0.10` exists and a request carries only `myipv6=2a01:4f8::10`
- **THEN** the AAAA record is set to `2a01:4f8::10` and the A record still holds `198.51.0.10`
