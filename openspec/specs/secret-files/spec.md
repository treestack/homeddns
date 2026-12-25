# secret-files Specification

## Purpose
Secret settings (server login and provider credentials) can be given as files named by `<NAME>_FILE`, so secrets from Docker, Kubernetes or a secret agent such as OpenBao or Vault Agent stay out of the process environment.

## Requirements

### Requirement: File variants of secret settings
The settings `AUTH_USERNAME`, `AUTH_PASSWORD`, `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY`, `NETCUP_API_PASSWORD`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` and `CLOUDFLARE_API_TOKEN` SHALL each also be accepted as `<NAME>_FILE`, naming a file whose content is the value. No other setting SHALL have a file variant.

#### Scenario: Password from a file
- **WHEN** `AUTH_PASSWORD_FILE` names a file containing `s3cret` and `AUTH_PASSWORD` is not set
- **THEN** the setting `AUTH_PASSWORD` is `s3cret`

#### Scenario: Provider credential from a file
- **WHEN** `CLOUDFLARE_API_TOKEN_FILE` names a file containing a token
- **THEN** the Cloudflare provider authenticates with that token

#### Scenario: Setting without a file variant
- **WHEN** `PORT_FILE` is set
- **THEN** it is ignored

### Requirement: File content
The value SHALL be the file content without trailing line breaks (`\n` or `\r\n`). Other whitespace SHALL be kept.

#### Scenario: Trailing newline
- **WHEN** the file contains `s3cret` followed by a newline
- **THEN** the value is `s3cret`

#### Scenario: Inner and leading whitespace
- **WHEN** the file contains ` a b`
- **THEN** the value is ` a b`

### Requirement: Same sources as other settings
`<NAME>_FILE` SHALL be read like any setting, from the Home Assistant options file and then the environment. The file SHALL be read each time the setting is looked up.

#### Scenario: From the options file
- **WHEN** the options file has `"netcup_api_key_file": "/secrets/key"`
- **THEN** `NETCUP_API_KEY` is the content of `/secrets/key`

#### Scenario: Changed file
- **WHEN** the file changes and the setting is looked up again
- **THEN** the new content is returned

### Requirement: One source per secret
Giving `<NAME>` and `<NAME>_FILE` both a non-empty value SHALL fail startup with an error naming both settings. An empty `<NAME>_FILE` SHALL be treated as not set.

#### Scenario: Both given
- **WHEN** `AUTH_PASSWORD` and `AUTH_PASSWORD_FILE` are both set
- **THEN** startup fails with an error naming both

#### Scenario: Empty file variable
- **WHEN** `AUTH_PASSWORD_FILE` is an empty string and `AUTH_PASSWORD` is set
- **THEN** the value of `AUTH_PASSWORD` is used

### Requirement: Unreadable or empty files fail startup
If the file of a set `<NAME>_FILE` is missing, unreadable or empty after trimming, startup SHALL fail with an error naming the setting and the file path.

#### Scenario: Missing file
- **WHEN** `NETCUP_API_KEY_FILE` names a file that does not exist
- **THEN** startup fails with an error naming `NETCUP_API_KEY_FILE` and the path

#### Scenario: Empty file
- **WHEN** the file named by `AUTH_PASSWORD_FILE` contains only a newline
- **THEN** startup fails with an error naming `AUTH_PASSWORD_FILE` and the path

### Requirement: Contents never disclosed
The file content SHALL NOT appear in log output or error messages at any level, not even partially. The file path MAY be logged.

#### Scenario: Debug log
- **WHEN** `LOG_LEVEL` is `debug` and a secret is read from a file
- **THEN** the log does not contain the file content

### Requirement: Credentials requirement still applies
`AUTH_USERNAME` and `AUTH_PASSWORD` SHALL count as set when their file variant provides a value, so the server starts with either form and the commands that do not serve HTTP still do not require them.

#### Scenario: Server with file credentials
- **WHEN** only `AUTH_USERNAME_FILE` and `AUTH_PASSWORD_FILE` are set, with valid files
- **THEN** the server starts
