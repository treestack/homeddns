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
When `SSL` is enabled, the server SHALL serve HTTPS only, using the configured certificate and key files. Otherwise it SHALL serve plain HTTP and log that TLS is off.

#### Scenario: TLS enabled
- **WHEN** `SSL` is `true` with valid certificate and key files
- **THEN** a client can update over HTTPS on the configured port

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
