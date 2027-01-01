# Spec Delta

## MODIFIED Requirements

### Requirement: Native TLS
When `SSL` is enabled, the server SHALL serve HTTPS only, using the configured certificate and key files, and SHALL stop at startup when they cannot be loaded. It SHALL serve a replaced certificate and key pair on connections accepted after the replacement, without a restart. When the replacement cannot be loaded, it SHALL keep serving the last loaded pair and log a warning naming the file. Otherwise it SHALL serve plain HTTP and log that TLS is off.

#### Scenario: TLS enabled
- **WHEN** `SSL` is `true` with valid certificate and key files
- **THEN** a client can update over HTTPS on the configured port

#### Scenario: Renewed certificate
- **WHEN** the certificate and key files are replaced with a renewed pair while the server runs
- **THEN** a client connecting afterwards is served the renewed certificate, without a restart

#### Scenario: Half-written replacement
- **WHEN** the certificate file is replaced by one that does not match the key file
- **THEN** the server keeps serving the previous certificate and logs a warning naming the file

#### Scenario: Unreadable certificate at startup
- **WHEN** `SSL` is `true` and the certificate file cannot be loaded
- **THEN** the server does not start and the error names the file
