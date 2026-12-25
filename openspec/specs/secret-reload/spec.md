# secret-reload Specification

## Purpose
Changed secret files are applied to the running server without a restart: the files of the `*_FILE` settings are polled, and the provider and the Basic Auth credentials are replaced once new contents have settled.

## Requirements

### Requirement: Watched settings
The server SHALL watch the files of the secret settings whose `<NAME>_FILE` variant is in effect at startup. Secrets given as direct values and `<NAME>_FILE` variables added later SHALL NOT be reloaded. Without any watched file, no watching SHALL take place.

#### Scenario: Direct value
- **WHEN** `CLOUDFLARE_API_TOKEN` is a direct value
- **THEN** a change of the process environment has no effect until restart

### Requirement: Reload interval
`SECRET_RELOAD_INTERVAL` SHALL be the number of seconds between checks of the watched files, a non-negative integer with default 10. `0` SHALL turn reloading off. An invalid value SHALL fail startup with an error naming the setting.

#### Scenario: Disabled
- **WHEN** `SECRET_RELOAD_INTERVAL` is `0` and a watched file changes
- **THEN** the running credentials stay unchanged

#### Scenario: Invalid
- **WHEN** `SECRET_RELOAD_INTERVAL` is `soon`
- **THEN** startup fails with an error naming `SECRET_RELOAD_INTERVAL`

### Requirement: Change detection by content
A change SHALL be detected by comparing the file content with the content in use, not by modification time, and the file SHALL be read through symbolic links each time.

#### Scenario: Symlink swap
- **WHEN** a Kubernetes secret volume replaces its `..data` link with a new directory
- **THEN** the changed content is detected

### Requirement: Changes settle
A changed set of values SHALL be applied only when two consecutive checks read the same new content, so that secrets made of several files are not applied half rotated.

#### Scenario: Key pair rotated one file at a time
- **WHEN** the access key file changes now and the secret key file one second later, within one interval
- **THEN** the provider is replaced once, with both new values

### Requirement: Credentials replaced together
When changed values are applied, a new provider SHALL be created from the new values and replace the current one, and the server SHALL use the new `AUTH_USERNAME` and `AUTH_PASSWORD` from the next request on. Requests that completed authentication earlier SHALL NOT be affected.

#### Scenario: Rotated password
- **WHEN** the file named by `AUTH_PASSWORD_FILE` changes and the change is applied
- **THEN** the old password is answered with 401 and the new one is accepted

#### Scenario: Rotated token
- **WHEN** the Cloudflare token file changes and the change is applied
- **THEN** the next update uses the new token

### Requirement: Running requests finish
Requests running when the provider is replaced SHALL finish with the old provider, which SHALL be released only after the last of them has finished. New requests SHALL use the new provider.

#### Scenario: Slow update during rotation
- **WHEN** an update is running at the old provider and the provider is replaced
- **THEN** the update completes at the old provider before it is released

### Requirement: Bad new values keep the old ones
If a watched file is missing, unreadable or empty, or the provider cannot be created from the new values, the running credentials SHALL stay in use, a warning naming the setting or provider error SHALL be logged, and the next check SHALL try again. A warning SHALL NOT repeat for an unchanged failure.

#### Scenario: Empty file
- **WHEN** a watched file is rendered empty
- **THEN** the old credentials stay in use and a warning names the setting and the path

#### Scenario: Fixed file
- **WHEN** the file later holds a valid value
- **THEN** it is applied and an info line says so

### Requirement: Reload makes no DNS call
Applying new values SHALL NOT call the DNS service. Credentials the DNS service rejects SHALL show as provider errors (`911`) on the next update, and a later corrected file SHALL be applied like any change.

#### Scenario: Wrong new token
- **WHEN** the token file holds a token Cloudflare rejects
- **THEN** the next update answers `911` and the log shows the provider error

### Requirement: Reloads logged without secrets
Each applied reload SHALL be logged at info level with the names of the settings that changed, never their values, not even partially.

#### Scenario: Log line
- **WHEN** `AUTH_PASSWORD` is reloaded
- **THEN** one info line names `AUTH_PASSWORD` and shows no value

### Requirement: Other state survives
A reload SHALL NOT reset the failed-login counters or the status history.

#### Scenario: Blocked client
- **WHEN** a client is blocked by the failed-login limit and credentials are reloaded
- **THEN** the client stays blocked until its window ends

### Requirement: Shutdown order
On shutdown, watching SHALL stop before the provider is released, and the current provider SHALL be released exactly once.

#### Scenario: Reload during shutdown
- **WHEN** the process receives SIGTERM while a change is waiting to settle
- **THEN** no new provider is created and the current one is released
