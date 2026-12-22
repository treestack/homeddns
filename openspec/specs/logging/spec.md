# logging Specification

## Purpose

Defines log levels, what is logged at which level, and the rule that secrets never appear in logs.

## Requirements

### Requirement: Log levels
`LOG_LEVEL` SHALL accept `debug`, `info`, `warn`, `warning` and `error`, case-insensitively; `true` and `1` SHALL mean debug; any other value SHALL mean info. Messages below the level SHALL NOT be written.

#### Scenario: Warn level
- **WHEN** `LOG_LEVEL` is `WARN`
- **THEN** info and debug messages are not written

#### Scenario: Debug shortcut
- **WHEN** `LOG_LEVEL` is `1`
- **THEN** debug messages are written

### Requirement: Log level from all sources
The log level SHALL apply from the first message after settings are loaded, including when it comes from the Home Assistant options file.

#### Scenario: Level in options file
- **WHEN** the options file sets `log_level: debug` and the environment does not set `LOG_LEVEL`
- **THEN** debug messages are written after the settings are loaded

### Requirement: Output
Log lines SHALL be written to standard output as text with a timestamp, the level and the message.

#### Scenario: Container logs
- **WHEN** the server runs in a container
- **THEN** its log lines appear in the container's standard output

### Requirement: Update outcomes logged
Each successful update SHALL be logged at info level with hostname and addresses, each `nochg` at info level, rejected hostnames and addresses at warn level, and provider errors at error level.

#### Scenario: Successful update
- **WHEN** `home.example.com` is updated to `198.51.0.10`
- **THEN** an info line names `home.example.com` and `198.51.0.10`

### Requirement: Secrets never logged
Passwords, API keys, API passwords, session identifiers, customer numbers and AWS secrets SHALL NOT appear in log output at any level, not even partially. Home Assistant options whose key contains `password`, `secret`, `key`, `token`, `hash` or `customer_number` SHALL be logged with the value hidden.

#### Scenario: Debug logging of options
- **WHEN** `LOG_LEVEL` is `debug` and the options file contains `netcup_api_password`
- **THEN** the option is logged with its value hidden

#### Scenario: Provider debug output
- **WHEN** `LOG_LEVEL` is `debug` and the netcup provider logs in
- **THEN** neither the API password nor the session identifier appears in the log
