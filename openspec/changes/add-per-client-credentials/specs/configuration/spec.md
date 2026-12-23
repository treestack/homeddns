# Spec Delta

## MODIFIED Requirements

### Requirement: Required credentials
The server SHALL require at least one client: `AUTH_USERNAME` with `AUTH_PASSWORD`, a client in `CLIENTS_FILE`, or a Home Assistant `clients` entry. If only one of `AUTH_USERNAME` and `AUTH_PASSWORD` is set, or no client exists, startup SHALL fail with an error naming the missing setting. Commands that do not serve HTTP SHALL NOT require clients.

#### Scenario: Missing password
- **WHEN** `AUTH_PASSWORD` is not set and the server is started
- **THEN** startup fails with an error naming `AUTH_PASSWORD`

#### Scenario: Update command without credentials
- **WHEN** `AUTH_USERNAME` and `AUTH_PASSWORD` are not set and `homeddns update` runs with provider settings and `DOMAIN`
- **THEN** the update runs

#### Scenario: Clients file only
- **WHEN** `AUTH_USERNAME` and `AUTH_PASSWORD` are not set and `CLIENTS_FILE` holds one client
- **THEN** the server starts

### Requirement: Home Assistant options file
When `ADDON_OPTIONS_PATH` is set, the JSON object in that file SHALL be read. Each key SHALL be converted to a setting name by upper-casing it and replacing spaces with underscores; values SHALL be converted to their text form. The list `clients` SHALL instead be read as clients, each with `name`, `password` and comma-separated `hostnames`.

#### Scenario: Key mapping
- **WHEN** the options file contains `"auth_password": "secret"` and `"allow_private_ips": true`
- **THEN** the settings `AUTH_PASSWORD` is `secret` and `ALLOW_PRIVATE_IPS` is `true`

#### Scenario: Clients list
- **WHEN** the options file contains `"clients": [{"name": "office", "password": "s3cret", "hostnames": "office.example.com"}]`
- **THEN** a client `office` with that password and hostname is configured

## ADDED Requirements

### Requirement: Clients file
`CLIENTS_FILE` SHALL name a TOML file with one table `[clients.<name>]` per client, holding `password_hash` and the list `hostnames`. A missing or unreadable file, invalid TOML, an unknown key, a missing `password_hash`, an empty `hostnames` list or a client name used twice across all sources SHALL fail startup with an error naming the file and the line or client.

#### Scenario: Two clients
- **WHEN** the file holds `[clients.home]` with `hostnames = ["home.example.com"]` and `[clients.office]` with `hostnames = ["office.example.com", "*.lab.example.com"]`, each with a `password_hash`
- **THEN** two clients with these hostnames are configured

#### Scenario: Typo in a key
- **WHEN** a client table contains `hostname = ["home.example.com"]`
- **THEN** startup fails naming the unknown key `hostname` and the client

#### Scenario: Duplicate name
- **WHEN** the file defines `home` and `AUTH_USERNAME` is also `home`
- **THEN** startup fails naming the duplicate client `home`
