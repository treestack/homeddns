# server-runtime Specification

## Purpose

Covers how the HTTP server listens, protects itself with timeouts, optionally serves TLS, and starts and stops cleanly.

## Requirements

### Requirement: Dual-stack listener
The server SHALL listen on the configured port on all local addresses, accepting both IPv4 and IPv6 connections.

#### Scenario: IPv6 client
- **WHEN** the server runs on port 8053 and a client connects over IPv6
- **THEN** the connection is accepted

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

### Requirement: Connection timeouts
The server SHALL limit reading a request to 15 seconds, handling and writing a response to 35 seconds, and idle keep-alive connections to 60 seconds. The write limit SHALL exceed the 30-second provider time limit, so a slow provider still produces a `911` answer.

#### Scenario: Slow client
- **WHEN** a client sends its request headers slower than 15 seconds
- **THEN** the connection is closed

#### Scenario: Slow provider
- **WHEN** the provider takes 20 seconds to answer an update
- **THEN** the client still receives the update response

### Requirement: Graceful shutdown
On SIGINT or SIGTERM the server SHALL stop accepting connections, let running requests finish for up to 30 seconds, release the provider and exit with status 0.

#### Scenario: Kubernetes pod stop
- **WHEN** the process receives SIGTERM while an update is running
- **THEN** the update completes, the provider is released and the process exits with status 0

### Requirement: Startup failure
If the server cannot listen, for example because the port is in use, the process SHALL release the provider and exit with a non-zero status and an error message.

#### Scenario: Port in use
- **WHEN** another process already listens on the configured port
- **THEN** the process exits with a non-zero status and an error naming the listen failure
