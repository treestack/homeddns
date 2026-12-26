## REMOVED Requirements

### Requirement: Credentials file fallback
**Reason**: The `<NAME>_FILE` variants of the three netcup settings cover reading credentials from files, for every provider, with secret reload and a standard one-value-per-file format.
**Migration**: Set `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY` and `NETCUP_API_PASSWORD`, or put each value in its own file and name it with `NETCUP_CUSTOMER_NUMBER_FILE`, `NETCUP_API_KEY_FILE` and `NETCUP_API_PASSWORD_FILE`.

## MODIFIED Requirements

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
