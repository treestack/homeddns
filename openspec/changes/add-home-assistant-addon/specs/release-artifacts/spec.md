# Spec Delta

## ADDED Requirements

### Requirement: Add-on image release
Each release SHALL also publish `ghcr.io/treestack/homeddns-addon` for linux/amd64, linux/arm64 and linux/arm/v7, with the same tag rules and the same keyless cosign signature as the main image.

#### Scenario: Verify the add-on image
- **WHEN** a user runs `cosign verify` on `ghcr.io/treestack/homeddns-addon:0.2.0` with the release workflow identity and the GitHub OIDC issuer
- **THEN** the verification succeeds
