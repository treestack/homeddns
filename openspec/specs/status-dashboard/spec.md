# status-dashboard Specification

## Purpose

A browser page that shows, per hostname, the addresses HomeDDNS last set, the result of the last update, and when the hostname was last updated and last changed.

## Requirements

### Requirement: Update history in memory
The server SHALL remember, per normalised hostname, the result of the last update that reached the provider: its addresses, its status, the time of that update and the time of the last `good`. It SHALL keep this in memory only; a restart SHALL start empty.

#### Scenario: Good update recorded
- **WHEN** an update sets `home.example.com` to `198.51.0.10` and answers `good`
- **THEN** the history shows `home.example.com` with `198.51.0.10`, status `good`, and both times set to the time of the update

#### Scenario: No change keeps change time
- **WHEN** `home.example.com` was changed at 10:00 and an update at 10:05 answers `nochg`
- **THEN** the history shows last update 10:05 and last change 10:00

### Requirement: Failed updates in history
A provider failure (`911`) SHALL update the status and the time of the last update but keep the stored addresses and last change time. Requests rejected before the provider is called SHALL NOT be recorded.

#### Scenario: Provider failure
- **WHEN** `home.example.com` was set to `198.51.0.10` and a later update fails with `911`
- **THEN** the history shows `198.51.0.10`, status `911` and the time of the failed update

#### Scenario: Rejected hostname
- **WHEN** an update answers `nohost` or `notfqdn`
- **THEN** the history is unchanged

### Requirement: Bounded history
The history SHALL hold at most 256 hostnames. When a new hostname would exceed the limit, the entry whose last update is oldest SHALL be dropped.

#### Scenario: Full history
- **WHEN** the history holds 256 hostnames and a new hostname is updated
- **THEN** the hostname updated longest ago is no longer shown

### Requirement: Status page
`GET /status` SHALL answer an HTML page listing every hostname in the history, sorted by name, with its addresses, status, last update and last change. With an empty history it SHALL say that no update was received since the server started. HEAD SHALL be allowed; other methods SHALL get HTTP 405.

#### Scenario: Page with entries
- **WHEN** an authenticated client sends `GET /status` after `home.example.com` was updated
- **THEN** the response is HTTP 200 HTML containing `home.example.com` and its address

#### Scenario: Wrong method
- **WHEN** an authenticated client sends `POST /status`
- **THEN** the response is HTTP 405

### Requirement: Self-contained status page
The status page SHALL load no external resources and run no scripts. It SHALL be sent with `Cache-Control: no-store` and a Content-Security-Policy that forbids scripts and framing.

#### Scenario: Security headers
- **WHEN** an authenticated client sends `GET /status`
- **THEN** the response has `Cache-Control: no-store` and a `Content-Security-Policy` containing `default-src 'none'` and `frame-ancestors 'none'`

### Requirement: Version on the status page
The status page SHALL show the version of the running server, the same value `homeddns version` prints. The version SHALL NOT appear on `/health` or on responses to unauthenticated requests.

#### Scenario: Version shown
- **WHEN** a server built as version `0.6.1` serves `GET /status` to an authenticated client
- **THEN** the page contains `Version 0.6.1`

#### Scenario: Not on the health endpoint
- **WHEN** a client sends `GET /health`
- **THEN** the response body is `OK` and contains no version

### Requirement: Status as JSON
When the `Accept` header of a `GET /status` request names `application/json` and does not name `text/html`, the response SHALL be JSON (`Content-Type: application/json`) with the fields `version`, `started` and `hostnames`. Each hostname entry SHALL have `hostname`, `status`, `addresses`, `last_update` and `last_change` (null when no change was seen), ordered as on the page, with times in RFC 3339 UTC. Every `/status` response SHALL carry `Vary: Accept` and `Cache-Control: no-store`.

#### Scenario: JSON requested
- **WHEN** an authenticated client sends `GET /status` with `Accept: application/json` after `home.example.com` was updated to `198.51.0.10` with result `good`
- **THEN** the response is JSON whose `hostnames` contains an entry with `hostname` `home.example.com`, `status` `good` and `addresses` `["198.51.0.10"]`

#### Scenario: Browser request
- **WHEN** an authenticated client sends `GET /status` with `Accept: text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8`
- **THEN** the response is the HTML page

#### Scenario: No change seen yet
- **WHEN** `home.example.com` has only had `nochg` results and JSON is requested
- **THEN** its entry has `"last_change": null`

#### Scenario: Empty history
- **WHEN** no update was received and JSON is requested
- **THEN** the response is JSON with `"hostnames": []`
