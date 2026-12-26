# provider-plugin-system Specification

## Purpose

Defines how DNS providers plug into HomeDDNS: the operations every provider offers, how providers become available in a build, and how one is selected at startup.

## Requirements

### Requirement: Provider contract
Every provider SHALL offer: a stable name; reading one record by zone, fully qualified name and type; creating or replacing one record; deleting one record conditionally; and releasing its resources. Reading a record that does not exist SHALL produce a distinct "not found" result.

#### Scenario: Reading a missing record
- **WHEN** the core reads an A record for `home.example.com` that does not exist at the DNS service
- **THEN** the provider reports "not found" and not a generic error

#### Scenario: Reading an existing record
- **WHEN** the core reads an existing AAAA record for `home.example.com`
- **THEN** the provider returns its name, type and value

### Requirement: Upsert reports whether anything changed
Creating or replacing a record SHALL report whether the DNS service was changed. If the record already has the requested value, the provider SHALL NOT send a write to the DNS service and SHALL report "unchanged".

#### Scenario: Value already current
- **WHEN** the A record for `home.example.com` is `198.51.0.10` and the core upserts `198.51.0.10`
- **THEN** no write is sent and the result is "unchanged"

#### Scenario: Value differs
- **WHEN** the A record for `home.example.com` is `198.51.0.10` and the core upserts `198.51.0.20`
- **THEN** the record is replaced and the result is "changed"

#### Scenario: Record does not exist yet
- **WHEN** no A record exists for `home.example.com` and the core upserts `198.51.0.20`
- **THEN** the record is created and the result is "changed"

### Requirement: Conditional delete
Deleting a record SHALL only remove it if it still holds the value given by the caller. Otherwise the provider SHALL report "not found" and change nothing.

#### Scenario: Value still matches
- **WHEN** the core deletes the A record `home.example.com` with value `198.51.0.10` and the record holds that value
- **THEN** the record is removed

#### Scenario: Value changed in the meantime
- **WHEN** the core deletes the A record `home.example.com` with value `198.51.0.10` but the record now holds `198.51.0.20`
- **THEN** nothing is removed and the result is "not found"

### Requirement: Zone hint
The core SHALL pass the zone it determined for a hostname with every record operation. A provider MAY ignore it when it discovers zones by itself.

#### Scenario: Zone passed through
- **WHEN** the core updates `home.dyn.example.com` with zone `dyn.example.com`
- **THEN** the provider receives `dyn.example.com` as the zone for that operation

### Requirement: Provider settings
A provider SHALL read its settings and credentials only through the settings lookup it is given at creation, so that every settings source works for every provider.

#### Scenario: Credentials from the Home Assistant options
- **WHEN** a provider's credentials are only present in the Home Assistant options file
- **THEN** the provider is created successfully with those credentials

### Requirement: Self-registering providers
Each provider included in a build SHALL register itself under a unique name. Two providers registering the same name SHALL make the program fail at startup.

#### Scenario: Duplicate registration
- **WHEN** two providers register under the name `netcup_ccp`
- **THEN** the program fails at startup with an error naming `netcup_ccp`

### Requirement: Provider selection
The provider SHALL be selected with the `DNS_PROVIDER` setting, compared case-insensitively. The name `route53` SHALL be accepted as an alias for `aws_route53`. An unknown name SHALL fail startup with an error listing the providers included in the build.

#### Scenario: Case-insensitive name
- **WHEN** `DNS_PROVIDER` is `Netcup_CCP` and the netcup provider is included
- **THEN** the netcup provider is used

#### Scenario: Unknown provider
- **WHEN** `DNS_PROVIDER` is `cloudflare` and no such provider is included
- **THEN** startup fails with an error that lists the available provider names

### Requirement: Default provider
When `DNS_PROVIDER` is not set, the system SHALL use `netcup_ccp` if it is included in the build, otherwise the only included provider. If neither applies, startup SHALL fail with an error saying `DNS_PROVIDER` is required.

#### Scenario: Default with netcup included
- **WHEN** `DNS_PROVIDER` is unset and the build includes `netcup_ccp`
- **THEN** the netcup provider is used

#### Scenario: Single other provider
- **WHEN** `DNS_PROVIDER` is unset and the build includes only one provider, which is not `netcup_ccp`
- **THEN** that provider is used

### Requirement: Provider resources released on shutdown
The system SHALL release the provider's resources when the server stops, including when the server fails to start listening.

#### Scenario: Listener fails
- **WHEN** the configured port is already in use
- **THEN** the provider's resources are released before the program exits with an error

### Requirement: Classified provider failures
A provider SHALL mark a failure it recognises with one of the reasons `credentials_rejected`, `rate_limited` or `zone_not_found`, keeping its error text for the log. The core SHALL classify any other failure as `timeout` when a time limit ran out, `provider_unreachable` when no connection could be made, and `provider_error` otherwise. The router's response SHALL NOT change.

#### Scenario: Marked failure
- **WHEN** a provider's Upsert fails with an error it marked `rate_limited`
- **THEN** the recorded reason is `rate_limited`, the log contains the provider's error text, and the router gets `911` with the addresses

#### Scenario: Time limit
- **WHEN** a provider call does not finish within the update time limit
- **THEN** the recorded reason is `timeout`

#### Scenario: Connection refused
- **WHEN** the provider's API host refuses the connection
- **THEN** the recorded reason is `provider_unreachable`

#### Scenario: Unrecognised failure
- **WHEN** a provider fails with an error it did not mark and that is neither a timeout nor a connection failure
- **THEN** the recorded reason is `provider_error`
