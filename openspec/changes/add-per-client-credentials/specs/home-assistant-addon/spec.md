# Spec Delta

## ADDED Requirements

### Requirement: Clients option
The add-on SHALL offer an optional list `clients` with `name`, `password` (a password field) and `hostnames` per entry. `auth_username` and `auth_password` SHALL be optional, so the add-on can run with clients only.

#### Scenario: Two routers
- **WHEN** a user adds clients `home` and `office` with their own passwords and hostnames and leaves `auth_password` empty
- **THEN** the add-on starts and each router can update only its own hostnames
