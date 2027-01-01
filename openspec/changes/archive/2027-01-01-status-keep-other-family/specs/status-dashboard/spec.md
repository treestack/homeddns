# Spec Delta

## MODIFIED Requirements

### Requirement: Update history in memory
The server SHALL remember, per normalised hostname, the result of the last update that reached the provider or was rejected for its address: its addresses, its status, the time of that update and the time a record last changed. A `good` or `nochg` SHALL replace the stored addresses only of the address families it carries and SHALL keep the stored address of every other family. It SHALL keep this in memory only; a restart SHALL start empty.

#### Scenario: Good update recorded
- **WHEN** an update sets `home.example.com` to `198.51.0.10` and answers `good`
- **THEN** the history shows `home.example.com` with `198.51.0.10`, status `good`, and both times set to the time of the update

#### Scenario: No change keeps change time
- **WHEN** `home.example.com` was changed at 10:00 and an update at 10:05 answers `nochg`
- **THEN** the history shows last update 10:05 and last change 10:00

#### Scenario: Families updated in separate requests
- **WHEN** `home.example.com` was set to `198.51.0.10` at 10:00 and an update at 10:05 sends `2a01:4f8::1` only
- **THEN** the history shows `198.51.0.10` and `2a01:4f8::1`, IPv4 first, with last update 10:05

#### Scenario: One family updated again
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` and an update sends `198.51.0.20` only
- **THEN** the history shows `198.51.0.20` and `2a01:4f8::1`, and not `198.51.0.10`

#### Scenario: Other family kept on nochg
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` and an update sends `2a01:4f8::1` only and answers `nochg`
- **THEN** the history still shows `198.51.0.10` and `2a01:4f8::1`
