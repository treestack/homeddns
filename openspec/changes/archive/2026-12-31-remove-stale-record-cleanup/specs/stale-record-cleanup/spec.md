## REMOVED Requirements

### Requirement: Cleanup is opt-in
**Reason**: Stale-record cleanup is removed (#36); a single-family request does not tell whether the client lost the other family.
**Migration**: Remove `CLEANUP_STALE_RECORD`; delete records of an unused family by hand at the DNS provider.

### Requirement: Remove the other family after a single-family update
**Reason**: Separate updaters per family deleted each other's records, and concurrent updates could delete both.
**Migration**: Delete records of an unused family by hand at the DNS provider.

### Requirement: No cleanup for dual-stack or failed updates
**Reason**: There is no cleanup any more.
**Migration**: None.

### Requirement: Read before delete
**Reason**: There is no cleanup any more.
**Migration**: None.

### Requirement: Cleanup never changes the response
**Reason**: There is no cleanup any more.
**Migration**: None.
