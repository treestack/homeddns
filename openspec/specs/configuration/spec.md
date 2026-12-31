# configuration Specification

## Purpose

Defines where settings come from, their names, defaults and validation.

## Requirements

### Requirement: Settings sources and precedence
Settings SHALL be read by name from two sources: the Home Assistant options file, then the process environment. A non-empty option value SHALL take precedence over the environment; an empty option value SHALL fall through to the environment.

#### Scenario: Option overrides environment
- **WHEN** the options file has `dns_ttl: 120` and the environment has `DNS_TTL=60`
- **THEN** the TTL is 120

#### Scenario: Empty option falls through
- **WHEN** the options file has `domain: ""` and the environment has `DOMAIN=example.com`
- **THEN** the domain is `example.com`

### Requirement: Home Assistant options file
When `ADDON_OPTIONS_PATH` is set, the JSON object in that file SHALL be read. Each key SHALL be converted to a setting name by upper-casing it and replacing spaces with underscores; values SHALL be converted to their text form.

#### Scenario: Key mapping
- **WHEN** the options file contains `"auth_password": "secret"` and `"allow_private_ips": true`
- **THEN** the settings `AUTH_PASSWORD` is `secret` and `ALLOW_PRIVATE_IPS` is `true`

### Requirement: Options file problems are not fatal
A missing, unreadable or invalid options file SHALL be logged as a warning and the environment SHALL be used alone. A permission error SHALL add a hint about file permissions. A file is invalid unless it holds exactly one JSON object and nothing else but whitespace.

#### Scenario: Invalid JSON
- **WHEN** `ADDON_OPTIONS_PATH` points to a file with invalid JSON
- **THEN** a warning is logged and settings are read from the environment

#### Scenario: Data after the object
- **WHEN** the options file contains `{"domain":"example.com"} trailing` or two JSON objects in a row
- **THEN** a warning is logged and no option from the file is used

### Requirement: Required credentials
`AUTH_USERNAME` and `AUTH_PASSWORD` SHALL be required by the server. Server startup SHALL fail with an error naming the missing setting. Commands that do not serve HTTP SHALL NOT require them.

#### Scenario: Missing password
- **WHEN** `AUTH_PASSWORD` is not set and the server is started
- **THEN** startup fails with an error naming `AUTH_PASSWORD`

#### Scenario: Update command without credentials
- **WHEN** `AUTH_USERNAME` and `AUTH_PASSWORD` are not set and `homeddns update` runs with provider settings and `DOMAIN`
- **THEN** the update runs

### Requirement: Setting names and defaults
The system SHALL support these settings with these defaults: `PORT` 8053, `DNS_TTL` 60, `DOMAIN` none, `ALLOWED_HOSTNAMES` none, `TRUSTED_PROXIES` none, `STATUS_USER_HEADER` none, `ALLOW_PRIVATE_IPS` false, `SSL` false, `CERTFILE` `/ssl/fullchain.pem`, `KEYFILE` `/ssl/privkey.pem`, `LOG_LEVEL` info, `LOG_FORMAT` auto, `DNS_PROVIDER` per the provider-selection rules.

#### Scenario: Minimal configuration
- **WHEN** only `AUTH_USERNAME`, `AUTH_PASSWORD` and provider credentials are set
- **THEN** the server listens on port 8053 without TLS and writes records with TTL 60

#### Scenario: Removed cleanup setting
- **WHEN** `CLEANUP_STALE_RECORD` is still set to `true` and an AAAA-only update succeeds while an A record exists
- **THEN** the server has started normally and the A record is left unchanged

### Requirement: Numeric validation
`PORT` SHALL be an integer from 1 to 65535 and `DNS_TTL` a positive integer. An invalid value SHALL fail startup with an error naming the setting.

#### Scenario: Port out of range
- **WHEN** `PORT` is `70000`
- **THEN** startup fails with an error naming `PORT`

#### Scenario: TTL not a number
- **WHEN** `DNS_TTL` is `one minute`
- **THEN** startup fails with an error naming `DNS_TTL`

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

### Requirement: Domain normalisation
`DOMAIN` SHALL be lower-cased and stripped of a trailing dot.

#### Scenario: Trailing dot
- **WHEN** `DOMAIN` is `Example.com.`
- **THEN** the configured domain is `example.com`

### Requirement: Certificate paths
`CERTFILE` and `KEYFILE` values not starting with `/` SHALL be resolved below `/ssl/`. When TLS is enabled, startup SHALL fail if either file does not exist, naming the missing file.

#### Scenario: Relative certificate path
- **WHEN** `SSL` is `true` and `CERTFILE` is `my.pem`
- **THEN** the certificate is read from `/ssl/my.pem`

#### Scenario: Missing key file
- **WHEN** `SSL` is `true` and the key file does not exist
- **THEN** startup fails with an error naming the key file path

### Requirement: Configuration summary
After loading, the system SHALL log the provider, domain, port, TTL and TLS state at info level, and SHALL NOT log any secret value. The port SHALL be the one the server uses, including a `--port` flag.

#### Scenario: Startup log
- **WHEN** the server starts
- **THEN** one info line names provider, domain, port, TTL and TLS state, and no password or API key appears in the log

#### Scenario: Port flag in the summary
- **WHEN** the server starts with `--port 18053` and `PORT` is not set
- **THEN** the summary line names port 18053
