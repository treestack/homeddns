# provider-netcup Specification

## Purpose

Manages DNS records of domains hosted at netcup through the netcup CCP JSON API, registered as the provider `netcup_ccp`.

## Requirements

### Requirement: Credentials from settings
The provider SHALL read `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY` and `NETCUP_API_PASSWORD` from the settings lookup, which resolves their `_FILE` variants, and from nowhere else.

#### Scenario: All credentials set
- **WHEN** all three settings are set
- **THEN** the provider is created

#### Scenario: Credentials file ignored
- **WHEN** only `NETCUP_CUSTOMER_NUMBER` is set and `~/.homeddns/netcup_credentials` contains `api_key` and `api_password`
- **THEN** creating the provider fails because the API key and password are missing

### Requirement: Incomplete credentials fail startup
If any of the three credentials is missing from the settings, creating the provider SHALL fail with an error that names the three settings and mentions their `_FILE` variants. Credential values SHALL NOT appear in the error.

#### Scenario: No credentials anywhere
- **WHEN** none of the settings are set
- **THEN** startup fails with an error naming `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY`, `NETCUP_API_PASSWORD` and `_FILE`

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
An update SHALL send only the record being created or replaced, carrying the existing record's ID when replacing, plus a delete for every further record of the same name and type. The first matching record SHALL be the one replaced. Other records of the zone SHALL NOT be sent. Records and deletes SHALL go in one `updateDnsRecords` call.

#### Scenario: Replace one record in a zone with many records
- **WHEN** the zone has 12 records and the A record for `home` changes
- **THEN** the update request contains exactly one record, with the existing ID and the new destination

#### Scenario: Duplicate records
- **WHEN** the zone has A records for `home` with IDs 101 and 102 and the A record for `home` changes
- **THEN** one `updateDnsRecords` call replaces record 101 with the new destination and deletes record 102, and no other record is sent

#### Scenario: Duplicates already at the requested address
- **WHEN** the zone has A records for `home` with IDs 101 and 102, both holding the requested destination
- **THEN** the update request deletes record 102, sends record 101 unchanged and the result is "changed"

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

### Requirement: Classified failures
The provider SHALL mark a rejected login as `credentials_rejected` and an API answer with status code 4013 as `rate_limited`.

#### Scenario: Wrong API key
- **WHEN** the netcup API rejects the login
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: Rate limit
- **WHEN** the netcup API answers a call with status code 4013
- **THEN** the failure is marked `rate_limited`
