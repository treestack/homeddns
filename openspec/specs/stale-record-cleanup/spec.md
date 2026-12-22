# stale-record-cleanup Specification

## Purpose

Optionally removes the outdated record of the other address family after an update, for example an old A record once a host behind CGNAT is only reachable over IPv6.

## Requirements

### Requirement: Cleanup is opt-in
Stale-record cleanup SHALL only run when `CLEANUP_STALE_RECORD` is enabled.

#### Scenario: Disabled by default
- **WHEN** `CLEANUP_STALE_RECORD` is unset and an AAAA-only update succeeds while an A record exists
- **THEN** the A record is left unchanged

### Requirement: Remove the other family after a single-family update
When enabled and a request updated exactly one address family successfully, the record of the other family for the same hostname SHALL be deleted if it exists.

#### Scenario: Switch to IPv6 only
- **WHEN** cleanup is enabled, an A record `198.51.0.10` exists and an AAAA-only update for the same hostname succeeds
- **THEN** the A record is deleted

#### Scenario: No stale record
- **WHEN** cleanup is enabled and no A record exists after an AAAA-only update
- **THEN** nothing is deleted

### Requirement: No cleanup for dual-stack or failed updates
Cleanup SHALL NOT run when a request carries addresses of both families or when the update failed.

#### Scenario: Dual-stack request
- **WHEN** cleanup is enabled and a request sets both A and AAAA
- **THEN** no record is deleted

#### Scenario: Update failed
- **WHEN** cleanup is enabled and the AAAA update returns a provider error
- **THEN** no record is deleted

### Requirement: Read before delete
The stale record SHALL be read first and deleted only if it still holds the value that was read.

#### Scenario: Record changed concurrently
- **WHEN** the A record changes between the read and the delete
- **THEN** it is not deleted

### Requirement: Cleanup never changes the response
Errors while reading or deleting the stale record SHALL be logged as warnings and SHALL NOT change the update response. A successful deletion SHALL be logged at info level with the removed value.

#### Scenario: Delete fails
- **WHEN** deleting the stale A record fails with a provider error after a changed AAAA record
- **THEN** the response is still `good` and a warning is logged
