# Spec Delta

## MODIFIED Requirements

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
