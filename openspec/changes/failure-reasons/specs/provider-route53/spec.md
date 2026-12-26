## ADDED Requirements

### Requirement: Classified failures
The provider SHALL mark AWS errors with the codes `AccessDenied`, `AccessDeniedException`, `InvalidClientTokenId`, `SignatureDoesNotMatch`, `UnrecognizedClientException`, `ExpiredToken` and `ExpiredTokenException` as `credentials_rejected`; `Throttling`, `ThrottlingException` and `PriorRequestNotComplete` as `rate_limited`; and `NoSuchHostedZone`, or finding no public hosted zone for the hostname, as `zone_not_found`.

#### Scenario: Missing permission
- **WHEN** Route53 answers `ChangeResourceRecordSets` with `AccessDenied`
- **THEN** the failure is marked `credentials_rejected`

#### Scenario: No hosted zone
- **WHEN** no public hosted zone matches the hostname
- **THEN** the failure is marked `zone_not_found`

#### Scenario: Throttled
- **WHEN** Route53 answers with `Throttling`
- **THEN** the failure is marked `rate_limited`
