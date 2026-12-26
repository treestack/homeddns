# cli Specification

## Purpose

Defines the commands and flags of the `homeddns` binary: running the server, a one-shot self-update, version output and listing providers.

## Requirements

### Requirement: Server is the default command
`homeddns server` SHALL run the HTTP server, and running `homeddns` without a command SHALL do the same. Arguments that start with a flag other than the global options (`--help`, `-h`, `--list-providers`) SHALL be passed to the server command.

#### Scenario: No arguments
- **WHEN** the binary is started without arguments
- **THEN** the HTTP server starts

#### Scenario: Server flag without a command
- **WHEN** the binary is started with `--port 9000`
- **THEN** the HTTP server starts on port 9000

### Requirement: Port flag
`homeddns server --port <n>` SHALL override the `PORT` setting.

#### Scenario: Flag wins
- **WHEN** `PORT` is `8053` and the server is started with `--port 9000`
- **THEN** the server listens on port 9000

### Requirement: One-shot update command
`homeddns update <hostname> [--type A|AAAA]` SHALL determine this machine's public address of the requested family (default A), set the record through the configured provider with the configured TTL, report whether it changed, and exit. `DOMAIN` SHALL be required and used as the zone.

#### Scenario: Update A record
- **WHEN** `DOMAIN` is `example.com` and `homeddns update home.example.com` runs on a host with public IPv4 `198.51.0.10`
- **THEN** the A record of `home.example.com` is set to `198.51.0.10` and the process exits with status 0

#### Scenario: Missing domain
- **WHEN** `DOMAIN` is not set
- **THEN** the command fails with an error naming `DOMAIN`

#### Scenario: Unsupported type
- **WHEN** the command is run with `--type CNAME`
- **THEN** it fails with a usage error

### Requirement: Public address lookup
The update command SHALL obtain its public address from an external lookup service for the requested family, SHALL reject a reply that is not a single address of that family, and SHALL give up after 30 seconds for the whole command.

#### Scenario: Wrong family returned
- **WHEN** the lookup for `--type AAAA` returns an IPv4 address
- **THEN** the command fails without changing any record

### Requirement: Version command
`homeddns version` SHALL print the version set at build time, or `dev` for builds without one, and exit without reading any settings.

#### Scenario: Version without configuration
- **WHEN** `homeddns version` runs without `AUTH_USERNAME` set
- **THEN** the version is printed and the process exits with status 0

### Requirement: List providers
`homeddns --list-providers` SHALL print the names of the providers included in the build, in alphabetical order, and exit without reading any settings.

#### Scenario: Default build
- **WHEN** `homeddns --list-providers` runs on a build with all providers
- **THEN** the output lists `netcup_ccp` and every other included provider

### Requirement: Exit status
Any configuration, provider or command error SHALL be printed to standard error and end the process with a non-zero status.

#### Scenario: Unknown provider
- **WHEN** `DNS_PROVIDER` is `unknown`
- **THEN** an error is printed and the exit status is non-zero

### Requirement: Help
`homeddns --help`, `homeddns -h` and `homeddns help` SHALL print the commands, global options and examples. `homeddns help <command>` and `<command> --help` SHALL print that command's usage, options and examples. Help SHALL be written to standard output, exit with status 0 and not read any setting. An unknown command after `help` SHALL be a command line mistake. On a terminal, section headings MAY be highlighted, following the color rules of the logging capability.

#### Scenario: Command help
- **WHEN** `homeddns update --help` or `homeddns help update` runs
- **THEN** the update command's usage, options and examples are printed and the exit status is 0

#### Scenario: Help without configuration
- **WHEN** `homeddns --help` runs without `AUTH_USERNAME`, `AUTH_PASSWORD` or provider credentials
- **THEN** the help is printed and the exit status is 0

#### Scenario: Unknown help topic
- **WHEN** `homeddns help nope` runs
- **THEN** an error names the unknown command and the exit status is 2

### Requirement: Health command
`homeddns health` SHALL request `/health` from the server on the local host, at the port from `--port` or `PORT` (default 8053), over HTTPS when `SSL` is true and HTTP otherwise, with a timeout of 5 seconds. It SHALL exit with status 0 if the answer is HTTP 200 and 1 otherwise, printing the reason to stderr. It SHALL NOT need credentials or provider settings.

#### Scenario: Server up
- **WHEN** the server listens on port 8053 and `homeddns health` runs with `PORT` unset
- **THEN** the command exits with status 0

#### Scenario: Server down
- **WHEN** nothing listens on the port
- **THEN** the command exits with status 1 and prints the reason to stderr

#### Scenario: TLS with a public certificate
- **WHEN** `SSL` is true and the server presents a certificate for `dyndns.example.com`
- **THEN** `homeddns health` connects to the local host over HTTPS without failing on the certificate's name, and exits with status 0

#### Scenario: No settings needed
- **WHEN** neither credentials nor `DNS_PROVIDER` are set and the server is up
- **THEN** the command exits with status 0
