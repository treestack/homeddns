# Spec Delta

## MODIFIED Requirements

### Requirement: Server is the default command
`homeddns server` SHALL run the HTTP server, and running `homeddns` without a command SHALL do the same. Arguments that start with a flag other than the global options (`--help`, `-h`, `--list-providers`) SHALL be passed to the server command.

#### Scenario: No arguments
- **WHEN** the binary is started without arguments
- **THEN** the HTTP server starts

#### Scenario: Server flag without a command
- **WHEN** the binary is started with `--port 9000`
- **THEN** the HTTP server starts on port 9000
