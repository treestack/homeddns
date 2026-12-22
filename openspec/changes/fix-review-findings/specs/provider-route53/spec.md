# Spec Delta

## MODIFIED Requirements

### Requirement: Conditional delete
A delete SHALL only act if the record set contains the given value. If it is the only value, the set SHALL be deleted exactly as it exists. If the set holds other values too, only the given value SHALL be removed and the others kept with the set's TTL. Otherwise the result SHALL be "not found". The delete SHALL only succeed if the set is still exactly as it was read; if it changed in the meantime, nothing SHALL be changed and the delete SHALL fail.

#### Scenario: Single-value set
- **WHEN** the A set holds only `198.51.0.10` and `198.51.0.10` is deleted
- **THEN** the record set is deleted

#### Scenario: Value no longer present
- **WHEN** the A set holds only `198.51.0.20` and `198.51.0.10` is deleted
- **THEN** nothing is changed and the result is "not found"

#### Scenario: Multi-value set
- **WHEN** the A set holds `198.51.0.10` and `198.51.0.11` and `198.51.0.10` is deleted
- **THEN** the set keeps only `198.51.0.11`

#### Scenario: Set changed during the delete
- **WHEN** the A set holds `198.51.0.10` and `198.51.0.11`, a delete of `198.51.0.10` reads it, and another update replaces the set with `198.51.0.30` before the delete writes
- **THEN** the set keeps `198.51.0.30` and the delete fails
