# Spec Delta

## ADDED Requirements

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
