# Spec Delta

## REMOVED Requirements

### Requirement: Registration
**Reason**: It tied the provider to single-provider builds, which are removed.
**Migration**: Replaced by "Provider name"; every build includes the provider.

## ADDED Requirements

### Requirement: Provider name
The provider SHALL register under the name `aws_route53`, so it can be selected with `DNS_PROVIDER=aws_route53` or the alias `route53`, and SHALL be part of every build.

#### Scenario: Listing the providers
- **WHEN** `homeddns --list-providers` runs
- **THEN** the output includes `aws_route53`
