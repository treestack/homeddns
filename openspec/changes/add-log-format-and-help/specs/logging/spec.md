# Spec Delta

## MODIFIED Requirements

### Requirement: Log level from all sources
The log level and log format SHALL apply from the first message after settings are loaded, including when they come from the Home Assistant options file. Messages about the loaded options SHALL be written after the final level and format are chosen.

#### Scenario: Level in options file
- **WHEN** the options file sets `log_level: debug` and the environment does not set `LOG_LEVEL`
- **THEN** debug messages are written after the settings are loaded

#### Scenario: Options listed at debug level
- **WHEN** the options file sets `log_level: debug` and `log_format: json`, and the environment sets neither
- **THEN** each option is logged at debug level as a JSON line, with secret values hidden

### Requirement: Output
Log lines SHALL be written to standard output with a timestamp, the level, the message and the message's fields, in the format selected by `LOG_FORMAT`.

#### Scenario: Container logs
- **WHEN** the server runs in a container
- **THEN** its log lines appear in the container's standard output

## ADDED Requirements

### Requirement: Log format
`LOG_FORMAT` SHALL accept `auto`, `pretty`, `text` and `json`, case-insensitively; empty means `auto`. `text` SHALL be slog's key-value text. `json` SHALL be one JSON object per line with `time`, `level`, `msg` and the fields. `pretty` SHALL be one line with a short time, the level, the message and the fields. `auto` SHALL be `pretty` on a terminal and `text` otherwise. Any other value SHALL fail configuration with an error naming the allowed values.

#### Scenario: Redirected output
- **WHEN** `LOG_FORMAT` is not set and standard output is a pipe or a container log
- **THEN** log lines are key-value text as before

#### Scenario: JSON
- **WHEN** `LOG_FORMAT` is `json`
- **THEN** every log line is a JSON object with `time`, `level`, `msg` and the message's fields

#### Scenario: Invalid format
- **WHEN** `LOG_FORMAT` is `bogus`
- **THEN** the server does not start and the error names `auto`, `pretty`, `text` and `json`

### Requirement: Colors
Colored output SHALL only be used when writing to a terminal, and never when `NO_COLOR` is set to a non-empty value or `TERM` is `dumb`. Control characters in messages and fields SHALL stay escaped in every format.

#### Scenario: No color
- **WHEN** `LOG_FORMAT` is `pretty`, output is a terminal and `NO_COLOR` is `1`
- **THEN** the log lines contain no ANSI escape sequences

#### Scenario: Line break in a field
- **WHEN** a field value contains a line break
- **THEN** the message is still written as one line

### Requirement: Startup line
The server SHALL log an info line `starting HomeDDNS` with its version before it starts listening.

#### Scenario: Version in the log
- **WHEN** a server built as version `0.3.0` starts
- **THEN** an info line `starting HomeDDNS` with `version=0.3.0` is written
