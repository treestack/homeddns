# Spec Delta

## MODIFIED Requirements

### Requirement: Hostname allowlist
Each client SHALL have an allowlist of hostnames and `*.suffix` patterns; for the `AUTH_USERNAME` client it is `ALLOWED_HOSTNAMES`, comma-separated. Entries SHALL be trimmed, lower-cased and stripped of one trailing dot; empty entries SHALL be ignored. A hostname not matched by the authenticated client's allowlist SHALL be answered with `nohost` and HTTP 403.

#### Scenario: Not listed
- **WHEN** `ALLOWED_HOSTNAMES` is `home.example.com` and the request names `nas.example.com`
- **THEN** the response is HTTP 403 with `nohost`

#### Scenario: Another client's hostname
- **WHEN** client `office` may update `office.example.com`, client `home` may update `home.example.com`, and `office` requests `home.example.com`
- **THEN** the response is HTTP 403 with `nohost`

### Requirement: Empty allowlist
When `ALLOWED_HOSTNAMES` is empty or unset, the `AUTH_USERNAME` client SHALL be allowed every valid hostname, and the server SHALL log a warning at startup that this client can update any hostname. Other clients SHALL always have a non-empty allowlist.

#### Scenario: No allowlist
- **WHEN** the server starts without `ALLOWED_HOSTNAMES`
- **THEN** a warning is logged and requests for any valid hostname are processed
