# provider-netcup Specification

## Purpose

Manages DNS records of domains hosted at netcup through the netcup CCP JSON API, registered as the provider `netcup_ccp`.

## Requirements

### Requirement: Credentials from settings
The provider SHALL read `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY` and `NETCUP_API_PASSWORD` from the settings lookup.

#### Scenario: All credentials set
- **WHEN** all three settings are set
- **THEN** the provider is created and no credentials file is read

### Requirement: Credentials file fallback
Credentials missing from the settings SHALL be filled from `~/.homeddns/netcup_credentials`, a file of `key = value` lines with the keys `customer_number`, `api_key` and `api_password`. Blank lines and lines starting with `#` SHALL be ignored; any other line that is not a known key SHALL be an error naming the file and line.

#### Scenario: Partial settings completed from file
- **WHEN** only `NETCUP_CUSTOMER_NUMBER` is set and the file contains `api_key` and `api_password`
- **THEN** the provider uses the customer number from the settings and the other two values from the file

#### Scenario: Unknown key in file
- **WHEN** line 3 of the file is `apikey = abc`
- **THEN** creating the provider fails with an error naming the file and line 3

### Requirement: Incomplete credentials fail startup
If any credential is still missing after the settings and the file are consulted, creating the provider SHALL fail with an error that names the three settings and the file path. Credential values SHALL NOT appear in the error.

#### Scenario: No credentials anywhere
- **WHEN** none of the settings are set and the file does not exist
- **THEN** startup fails with an error naming `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY`, `NETCUP_API_PASSWORD` and `~/.homeddns/netcup_credentials`

### Requirement: Shared API session
The provider SHALL log in once and reuse the API session for subsequent calls. A session unused for more than 10 minutes SHALL be replaced by a new login before its next use. Concurrent requests SHALL NOT cause more than one login at a time. A request waiting for another request's use of the session SHALL stop waiting when its time limit runs out and fail with a timeout error.

#### Scenario: Session reused
- **WHEN** two updates are processed 2 minutes apart
- **THEN** only one login is sent to the API

#### Scenario: Idle session replaced
- **WHEN** an update arrives 11 minutes after the last API call
- **THEN** the provider logs in again before sending the update

#### Scenario: Concurrent first use
- **WHEN** two updates arrive at the same time and no session exists
- **THEN** exactly one login is sent

#### Scenario: Waiting past the time limit
- **WHEN** an update waits for the session while another update's API call is stuck, and its 30-second limit runs out
- **THEN** it stops waiting, sends nothing and answers `911` within the limit

### Requirement: Retry once on rejected session
If the API rejects a call that uses a session, the provider SHALL discard the session, log in again and repeat the call once. A second rejection SHALL be returned as an error.

#### Scenario: Session expired at netcup
- **WHEN** the API rejects `infoDnsRecords` because the session expired
- **THEN** the provider logs in again, repeats the call and succeeds

#### Scenario: Persistent rejection
- **WHEN** the API rejects the call again after the new login
- **THEN** the provider returns an error and sends no third attempt

### Requirement: No retry on rate limit
A call rejected with the API's rate-limit status SHALL NOT be retried; the provider SHALL return the error immediately.

#### Scenario: Rate limited call
- **WHEN** the API answers `infoDnsRecords` with its rate-limit status
- **THEN** the provider sends no new login and no second `infoDnsRecords` and returns an error

### Requirement: Relative record names
The provider SHALL address records by their name relative to the zone: `@` for the zone apex, otherwise the labels before the zone (for example `home`, `*`, `a.b`). Name and type SHALL be matched case-insensitively.

#### Scenario: Apex record
- **WHEN** the core updates `example.com` in zone `example.com`
- **THEN** the netcup record with hostname `@` is used

#### Scenario: Wildcard record
- **WHEN** the core updates `*.example.com` in zone `example.com`
- **THEN** the netcup record with hostname `*` is used

### Requirement: Delta-only updates
An update SHALL send only the record being created or replaced, carrying the existing record's ID when replacing. Other records of the zone SHALL NOT be sent.

#### Scenario: Replace one record in a zone with many records
- **WHEN** the zone has 12 records and the A record for `home` changes
- **THEN** the update request contains exactly one record, with the existing ID and the new destination

### Requirement: Delete by flag
A conditional delete SHALL send the matching record with the API's delete flag set, and only that record.

#### Scenario: Delete stale record
- **WHEN** the core deletes the A record `home` with value `198.51.0.10` and it holds that value
- **THEN** one record with the delete flag set is sent

### Requirement: TTL not managed
The provider SHALL ignore the requested TTL, because netcup sets TTLs per zone. Records read from netcup SHALL report no TTL.

#### Scenario: TTL ignored
- **WHEN** the core upserts a record with TTL 60
- **THEN** the request to netcup contains no TTL

### Requirement: API errors
HTTP errors, unreadable responses and API error statuses SHALL be returned as errors that name the API action. Response bodies SHALL be read only up to a fixed size limit. The API's rate-limit status SHALL be logged as a warning that names the rate limit.

#### Scenario: Rate limit
- **WHEN** the API answers an action with its rate-limit status code
- **THEN** a warning about the netcup rate limit is logged and the action fails with an error

### Requirement: Logout on close
Releasing the provider SHALL log out the current session, if any.

#### Scenario: Server shutdown with active session
- **WHEN** the server shuts down after updates were processed
- **THEN** a logout for the session is sent to the API
