## ADDED Requirements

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
