## MODIFIED Requirements

### Requirement: Update history in memory
The server SHALL remember, per normalised hostname, the result of the last update that reached the provider or was rejected for its address: its addresses, its status, the time of that update and the time a record last changed. It SHALL keep this in memory only; a restart SHALL start empty.

#### Scenario: Good update recorded
- **WHEN** an update sets `home.example.com` to `198.51.0.10` and answers `good`
- **THEN** the history shows `home.example.com` with `198.51.0.10`, status `good`, and both times set to the time of the update

#### Scenario: No change keeps change time
- **WHEN** `home.example.com` was changed at 10:00 and an update at 10:05 answers `nochg`
- **THEN** the history shows last update 10:05 and last change 10:00

### Requirement: Failed updates in history
A `911` SHALL update the status and the time of the last update. It SHALL keep the stored address of every record that was not changed, and store the new address of a record that was changed before another record failed, setting the last change time; otherwise the last change time SHALL be kept. A `911` for an unusable address SHALL be recorded once the hostname passed validation and `ALLOWED_HOSTNAMES`. `nohost` and `notfqdn` SHALL NOT be recorded.

#### Scenario: Provider failure
- **WHEN** `home.example.com` was set to `198.51.0.10` and a later update fails with `911`
- **THEN** the history shows `198.51.0.10`, status `911`, the time of the failed update, and the earlier last change time

#### Scenario: Rejected hostname
- **WHEN** an update answers `nohost` or `notfqdn`
- **THEN** the history is unchanged

#### Scenario: Rejected address
- **WHEN** `home.example.com` is allowed, was set to `198.51.0.10`, and an update sends `myip=100.64.1.2`
- **THEN** the router gets `911`, and the history shows `198.51.0.10` with status `911`

#### Scenario: IPv4 changed, IPv6 failed
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` since 10:00, and an update at 10:05 to `198.51.0.20` and `2a01:4f8::2` changes the A record and then fails on the AAAA record
- **THEN** the history shows `198.51.0.20` and `2a01:4f8::1` with status `911`, last update 10:05 and last change 10:05
