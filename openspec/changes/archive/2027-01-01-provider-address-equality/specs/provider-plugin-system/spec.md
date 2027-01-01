# Spec Delta

## MODIFIED Requirements

### Requirement: Upsert reports whether anything changed
Creating or replacing a record SHALL report whether the DNS service was changed. If the record already has the requested value, the provider SHALL NOT send a write to the DNS service and SHALL report "unchanged". Two values SHALL count as the same when they denote the same IP address, whatever their spelling; values that are not addresses SHALL be compared without regard to case.

#### Scenario: Value already current
- **WHEN** the A record for `home.example.com` is `198.51.0.10` and the core upserts `198.51.0.10`
- **THEN** no write is sent and the result is "unchanged"

#### Scenario: Same address in another spelling
- **WHEN** the AAAA record for `home.example.com` is `2a01:4f8:0:0:0:0:0:10` and the core upserts `2a01:4f8::10`
- **THEN** no write is sent and the result is "unchanged"

#### Scenario: Value differs
- **WHEN** the A record for `home.example.com` is `198.51.0.10` and the core upserts `198.51.0.20`
- **THEN** the record is replaced and the result is "changed"

#### Scenario: Record does not exist yet
- **WHEN** no A record exists for `home.example.com` and the core upserts `198.51.0.20`
- **THEN** the record is created and the result is "changed"
