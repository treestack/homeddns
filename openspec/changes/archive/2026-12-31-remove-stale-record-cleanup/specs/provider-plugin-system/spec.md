## ADDED Requirements

### Requirement: Provider operations
Every provider SHALL offer: a stable name; creating or replacing one record by zone, fully qualified name and type; and releasing its resources. Creating or replacing a record SHALL leave every record of another name or type unchanged.

#### Scenario: Other family untouched
- **WHEN** the A record for `home.example.com` is `198.51.0.10` and the core upserts the AAAA record `2a01:4f8::10`
- **THEN** the A record still holds `198.51.0.10`

## REMOVED Requirements

### Requirement: Provider contract
**Reason**: Replaced by "Provider operations": reading a record was only needed by stale-record cleanup, which is removed.
**Migration**: None; providers no longer implement `Get`.

### Requirement: Conditional delete
**Reason**: Only stale-record cleanup deleted records, and it is removed.
**Migration**: None; providers no longer implement `Delete`.
