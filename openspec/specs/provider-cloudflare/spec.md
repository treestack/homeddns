# provider-cloudflare Specification

## Purpose

Defines the Cloudflare DNS provider: credentials, zone selection and how records are read, written and deleted through the Cloudflare API.

## Requirements

### Requirement: Provider name
The provider SHALL register under the name `cloudflare` and SHALL be part of every build.

#### Scenario: Select Cloudflare
- **WHEN** `DNS_PROVIDER` is `cloudflare`
- **THEN** updates are written through the Cloudflare API

### Requirement: API token
The provider SHALL authenticate with the API token from `CLOUDFLARE_API_TOKEN`, sent as a bearer token. Startup SHALL fail with an error naming `CLOUDFLARE_API_TOKEN` when it is missing.

#### Scenario: Missing token
- **WHEN** `DNS_PROVIDER` is `cloudflare` and `CLOUDFLARE_API_TOKEN` is not set
- **THEN** startup fails with an error naming `CLOUDFLARE_API_TOKEN`

### Requirement: Token is not logged
The API token SHALL NOT appear in log output or error messages.

#### Scenario: Rejected token
- **WHEN** the API rejects the token
- **THEN** the error names the operation and Cloudflare's error message, but not the token

### Requirement: Fixed zone
When `CLOUDFLARE_ZONE_ID` is set, every operation SHALL use that zone and no zone listing SHALL be requested.

#### Scenario: Zone ID set
- **WHEN** `CLOUDFLARE_ZONE_ID` is `023e105f4ecef8ad9ca31a8372d0c353`
- **THEN** record calls go to that zone and zones are never listed

### Requirement: Zone discovery
Without `CLOUDFLARE_ZONE_ID`, the zone of a hostname SHALL be the active zone whose name equals the hostname or its longest parent domain. Discovered zones SHALL be cached per hostname for the lifetime of the process; failed lookups SHALL NOT be cached.

#### Scenario: Zone of a subdomain
- **WHEN** the account has the zone `example.com` and `home.example.com` is updated
- **THEN** the record is written in `example.com`

#### Scenario: No zone
- **WHEN** no zone matches `home.example.org`
- **THEN** the update fails with an error naming the hostname

### Requirement: Reading a record
Reading SHALL return a record with exactly the requested name and type, with its value and TTL; a proxied record SHALL report TTL 0 (automatic). No record SHALL be reported as "not found".

#### Scenario: Existing record
- **WHEN** `home.example.com` has an A record `198.51.0.10` with TTL 60
- **THEN** reading the A record returns `198.51.0.10` and TTL 60

### Requirement: Upsert
An upsert SHALL leave exactly one record with the requested value for the name and type. It SHALL send nothing and report "unchanged" when exactly one record exists with that value and either the configured TTL or the proxy turned on. Otherwise all existing records of the name and type SHALL be deleted and the new record created in one atomic batch, with the configured TTL.

#### Scenario: New record
- **WHEN** `home.example.com` has no A record and is updated to `198.51.0.10`
- **THEN** one A record `198.51.0.10` with the configured TTL is created, not proxied

#### Scenario: Unchanged
- **WHEN** the only A record already holds `198.51.0.10` with the configured TTL
- **THEN** nothing is sent and the result is "unchanged"

#### Scenario: Several records
- **WHEN** `home.example.com` has A records `198.51.0.10` and `198.51.0.11` and is updated to `198.51.0.12`
- **THEN** both are removed and one record `198.51.0.12` is created in the same batch

### Requirement: Proxy setting kept
An upsert that replaces existing records SHALL copy the proxy setting, comment and tags of the first existing record to the new one. A proxied record SHALL be written with an automatic TTL.

#### Scenario: Proxied record
- **WHEN** the A record of `home.example.com` is proxied and is updated to a new address
- **THEN** the new record is proxied with an automatic TTL

### Requirement: Conditional delete
A delete SHALL remove only the record of the name and type that holds the given value, and keep other records. If no record holds the value, nothing SHALL be changed and the result SHALL be "not found". If the record was replaced or removed between reading and deleting, nothing SHALL be changed and the delete SHALL fail.

#### Scenario: One of several
- **WHEN** `home.example.com` has A records `198.51.0.10` and `198.51.0.11` and `198.51.0.10` is deleted
- **THEN** only the record `198.51.0.11` remains

#### Scenario: Replaced during the delete
- **WHEN** a delete of `198.51.0.10` reads the record, and another update replaces it with `198.51.0.30` before the delete is sent
- **THEN** the record `198.51.0.30` remains and the delete fails

### Requirement: API errors
Errors from the Cloudflare API SHALL be returned with the operation, the hostname and Cloudflare's error codes and messages, so they appear in the update's error log.

#### Scenario: TTL out of range
- **WHEN** `DNS_TTL` is 30 on a non-Enterprise zone and an update is sent
- **THEN** the update fails and the error contains Cloudflare's message about the TTL

### Requirement: Nothing to release
Closing the provider SHALL succeed without contacting Cloudflare.

#### Scenario: Shutdown
- **WHEN** the server shuts down
- **THEN** no request is sent to Cloudflare

### Requirement: Classified failures
The provider SHALL mark API answers with HTTP status 401 or 403 as `credentials_rejected`, with 429 as `rate_limited`, and finding no zone for the hostname as `zone_not_found`.

#### Scenario: Token without permission
- **WHEN** the Cloudflare API answers with HTTP 403
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: Rate limit
- **WHEN** the Cloudflare API answers with HTTP 429
- **THEN** the failure is marked `rate_limited`

#### Scenario: No zone
- **WHEN** no Cloudflare zone matches the hostname
- **THEN** the failure is marked `zone_not_found`
