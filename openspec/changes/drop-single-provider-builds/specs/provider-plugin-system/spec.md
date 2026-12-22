# Spec Delta

## REMOVED Requirements

### Requirement: Single-provider builds
**Reason**: The binary-size saving does not justify the build-tag structure; every build now includes all providers.
**Migration**: Build without tags. Select the provider at runtime with `DNS_PROVIDER`.
