## MODIFIED Requirements

### Requirement: Boolean settings
Boolean settings SHALL be true for `true` or `1` and false for `false`, `0` or an unset or empty value, compared case-insensitively. Any other value SHALL fail startup with an error naming the setting.

#### Scenario: Upper-case true
- **WHEN** `ALLOW_PRIVATE_IPS` is `TRUE`
- **THEN** private addresses are accepted

#### Scenario: Explicit false
- **WHEN** `SSL` is `False`
- **THEN** the server serves plain HTTP

#### Scenario: Unknown value
- **WHEN** `SSL` is `yes`
- **THEN** startup fails with an error naming `SSL`
