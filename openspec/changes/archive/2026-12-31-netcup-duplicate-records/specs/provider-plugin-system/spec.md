## ADDED Requirements

### Requirement: One record per name and type
After a successful upsert exactly one record of the name and type SHALL exist, holding the requested value. Further records of the same name and type SHALL be removed in the same write. The provider SHALL report "unchanged" only when exactly one such record exists and already holds the requested value.

#### Scenario: Duplicates converge
- **WHEN** `home.example.com` has two A records `198.51.0.10` and `198.51.0.11` and the core upserts `198.51.0.12`
- **THEN** one A record `198.51.0.12` remains and the result is "changed"

#### Scenario: Duplicate with the current value
- **WHEN** `home.example.com` has two A records that both hold `198.51.0.10` and the core upserts `198.51.0.10`
- **THEN** one A record `198.51.0.10` remains and the result is "changed"
