# provider-route53 Specification

## Purpose

Manages A and AAAA records in AWS Route53 public hosted zones, registered as the provider `aws_route53`.

## Requirements

### Requirement: Provider name
The provider SHALL register under the name `aws_route53`, so it can be selected with `DNS_PROVIDER=aws_route53` or the alias `route53`, and SHALL be part of every build.

#### Scenario: Listing the providers
- **WHEN** `homeddns --list-providers` runs
- **THEN** the output includes `aws_route53`

### Requirement: Credentials
The provider SHALL use the standard AWS credential chain. When `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` are available from the settings lookup, they SHALL be used as static credentials, with `AWS_SESSION_TOKEN` if set. When exactly one of the two is available, startup SHALL fail with an error naming the missing setting and its `_FILE` variant, instead of falling back to the chain. `AWS_REGION` from the settings lookup SHALL be used if set.

#### Scenario: Keys from the Home Assistant options
- **WHEN** `aws_access_key_id` and `aws_secret_access_key` are only set in the Home Assistant options file
- **THEN** the provider signs its requests with those keys

#### Scenario: IRSA in Kubernetes
- **WHEN** no access keys are set and the pod has a web identity token for an IAM role
- **THEN** the provider uses that role's credentials

#### Scenario: Only the access key ID is set
- **WHEN** `AWS_ACCESS_KEY_ID` is set and neither `AWS_SECRET_ACCESS_KEY` nor `AWS_SECRET_ACCESS_KEY_FILE` is
- **THEN** the server does not start and the error names `AWS_SECRET_ACCESS_KEY`

#### Scenario: Only the secret key is set
- **WHEN** `AWS_SECRET_ACCESS_KEY` is set and neither `AWS_ACCESS_KEY_ID` nor `AWS_ACCESS_KEY_ID_FILE` is
- **THEN** the server does not start and the error names `AWS_ACCESS_KEY_ID`

### Requirement: Credentials are not logged
Access keys, secret keys and session tokens SHALL NOT appear in log output or error messages.

#### Scenario: Debug logging
- **WHEN** `LOG_LEVEL` is `debug` and the provider is created with static keys
- **THEN** neither key appears in the log

### Requirement: Fixed hosted zone
When `ROUTE53_ZONE_ID` is set, every operation SHALL use that hosted zone and no zone listing SHALL be requested. A leading `/hostedzone/` SHALL be accepted.

#### Scenario: Minimal IAM permissions
- **WHEN** `ROUTE53_ZONE_ID` is `/hostedzone/Z0123456789ABC` and the role may not list hosted zones
- **THEN** updates succeed in zone `Z0123456789ABC`

### Requirement: Hosted zone discovery
Without `ROUTE53_ZONE_ID`, the zone of a hostname SHALL be the public hosted zone whose name equals the hostname or is its longest suffix at a label boundary. Private hosted zones SHALL be ignored, and all pages of the zone listing SHALL be considered. The zone hint from the core SHALL NOT override discovery. When several public hosted zones carry that longest matching name, the operation SHALL fail with an error naming the hostname, the zone name, the zone IDs and `ROUTE53_ZONE_ID`.

#### Scenario: Delegated subzone
- **WHEN** public zones `example.com` and `dyn.example.com` exist and the hostname is `home.dyn.example.com`
- **THEN** zone `dyn.example.com` is used

#### Scenario: Private zone with the same name
- **WHEN** a private and a public zone `example.com` exist
- **THEN** the public zone is used

#### Scenario: Label boundary
- **WHEN** only public zone `ample.com` exists and the hostname is `home.example.com`
- **THEN** no zone is found

#### Scenario: No matching zone
- **WHEN** no public zone matches `home.example.org`
- **THEN** the operation fails with an error naming the hostname

#### Scenario: Two public zones of the same name
- **WHEN** two public zones `example.com` exist and the hostname is `home.example.com`
- **THEN** no record is changed and the error names both zone IDs and `ROUTE53_ZONE_ID`

#### Scenario: Ambiguity below the longest match
- **WHEN** two public zones `example.com` and one public zone `dyn.example.com` exist and the hostname is `home.dyn.example.com`
- **THEN** zone `dyn.example.com` is used

### Requirement: Zone cache
Discovered zones SHALL be cached per hostname for the lifetime of the process. Failed lookups SHALL NOT be cached. Concurrent requests SHALL be safe.

#### Scenario: Second update
- **WHEN** `home.example.com` is updated twice
- **THEN** the hosted zones are listed only once

#### Scenario: Zone created later
- **WHEN** a lookup for `home.example.org` failed and the zone `example.org` is created afterwards
- **THEN** the next update for `home.example.org` finds it

### Requirement: Reading a record
Reading SHALL return the record set with exactly the requested name and type, with its first value and its TTL. Route53's escaped wildcard (`\052`) SHALL match `*`. A missing record set SHALL be reported as "not found".

#### Scenario: Wildcard record
- **WHEN** the A record set `\052.example.com.` exists in Route53
- **THEN** reading `*.example.com` type A returns it

#### Scenario: Neighbouring record
- **WHEN** only `home2.example.com` exists and `home.example.com` is read
- **THEN** the result is "not found"

### Requirement: Upsert
An upsert SHALL write the record set with the single requested value and the configured TTL. It SHALL send nothing and report "unchanged" only when the set already holds exactly that one value with that TTL. A multi-value set SHALL be replaced by the single value.

#### Scenario: New record
- **WHEN** no A record exists for `home.example.com` and `198.51.0.10` with TTL 60 is upserted
- **THEN** an A record set with that single value and TTL 60 is created

#### Scenario: Unchanged
- **WHEN** the A set holds only `198.51.0.10` with TTL 60 and the same is upserted
- **THEN** no change is sent and the result is "unchanged"

#### Scenario: TTL changed
- **WHEN** the A set holds only `198.51.0.10` with TTL 300 and `198.51.0.10` with TTL 60 is upserted
- **THEN** the set is rewritten with TTL 60 and the result is "changed"

#### Scenario: Round-robin set
- **WHEN** the A set holds `198.51.0.10` and `198.51.0.11` and `198.51.0.10` is upserted
- **THEN** the set is replaced by the single value `198.51.0.10` and the result is "changed"

### Requirement: Alias and routing-policy records untouched
Record sets that are aliases or use a routing policy (set identifier) SHALL NOT be changed or deleted; operations on them SHALL fail with an error that says so.

#### Scenario: Alias record with the same name
- **WHEN** `home.example.com` type A is an alias to a load balancer and an update for it arrives
- **THEN** no change is sent and the update answers `911`

### Requirement: API errors
Errors from the Route53 API SHALL be returned with the operation and hostname, so they appear in the update's error log.

#### Scenario: Access denied
- **WHEN** the IAM role may not change record sets
- **THEN** the update answers `911` and the log names the hostname and the access-denied error

### Requirement: Nothing to release
Closing the provider SHALL succeed without contacting AWS.

#### Scenario: Shutdown
- **WHEN** the server shuts down
- **THEN** the provider closes without an API call

### Requirement: Classified failures
The provider SHALL mark AWS errors with the codes `AccessDenied`, `AccessDeniedException`, `InvalidClientTokenId`, `SignatureDoesNotMatch`, `UnrecognizedClientException`, `ExpiredToken` and `ExpiredTokenException` as `credentials_rejected`; `Throttling`, `ThrottlingException` and `PriorRequestNotComplete` as `rate_limited`; and `NoSuchHostedZone`, finding no public hosted zone for the hostname, or finding several of the same name, as `zone_not_found`.

#### Scenario: Missing permission
- **WHEN** Route53 answers `ChangeResourceRecordSets` with `AccessDenied`
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: No hosted zone
- **WHEN** no public hosted zone matches the hostname
- **THEN** the failure is marked `zone_not_found`

#### Scenario: Several hosted zones of one name
- **WHEN** several public hosted zones carry the name discovery settled on
- **THEN** the failure is marked `zone_not_found`

#### Scenario: Throttled
- **WHEN** Route53 answers with `Throttling`
- **THEN** the failure is marked `rate_limited`
