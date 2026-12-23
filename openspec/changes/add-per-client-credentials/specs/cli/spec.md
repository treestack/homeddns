# Spec Delta

## ADDED Requirements

### Requirement: Hash a password
`homeddns hash-password` SHALL read a password from standard input, without echo on a terminal, and print its bcrypt hash with cost 12, for use in `CLIENTS_FILE`. It SHALL NOT read any setting. An empty password SHALL be a command line mistake.

#### Scenario: Hash from a pipe
- **WHEN** `printf s3cret | homeddns hash-password` runs
- **THEN** a bcrypt hash starting with `$2a$12$` that verifies `s3cret` is printed and the exit status is 0
