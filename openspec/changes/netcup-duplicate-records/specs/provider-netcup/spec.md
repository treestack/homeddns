## MODIFIED Requirements

### Requirement: Delta-only updates
An update SHALL send only the record being created or replaced, carrying the existing record's ID when replacing, plus a delete for every further record of the same name and type. The first matching record SHALL be the one replaced. Other records of the zone SHALL NOT be sent. Records and deletes SHALL go in one `updateDnsRecords` call.

#### Scenario: Replace one record in a zone with many records
- **WHEN** the zone has 12 records and the A record for `home` changes
- **THEN** the update request contains exactly one record, with the existing ID and the new destination

#### Scenario: Duplicate records
- **WHEN** the zone has A records for `home` with IDs 101 and 102 and the A record for `home` changes
- **THEN** one `updateDnsRecords` call replaces record 101 with the new destination and deletes record 102, and no other record is sent

#### Scenario: Duplicates already at the requested address
- **WHEN** the zone has A records for `home` with IDs 101 and 102, both holding the requested destination
- **THEN** the update request deletes record 102, sends record 101 unchanged and the result is "changed"
