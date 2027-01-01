# status-dashboard Specification

## Purpose

A browser page that shows, per hostname, the addresses HomeDDNS last set, the result of the last update, and when the hostname was last updated and last changed.

## Requirements

### Requirement: Update history in memory
The server SHALL remember, per normalised hostname, the result of the last update that reached the provider or was rejected for its address: its addresses, its status, the time of that update and the time a record last changed. A `good` or `nochg` SHALL replace the stored addresses only of the address families it carries and SHALL keep the stored address of every other family. It SHALL keep this in memory only; a restart SHALL start empty.

#### Scenario: Good update recorded
- **WHEN** an update sets `home.example.com` to `198.51.0.10` and answers `good`
- **THEN** the history shows `home.example.com` with `198.51.0.10`, status `good`, and both times set to the time of the update

#### Scenario: No change keeps change time
- **WHEN** `home.example.com` was changed at 10:00 and an update at 10:05 answers `nochg`
- **THEN** the history shows last update 10:05 and last change 10:00

#### Scenario: Families updated in separate requests
- **WHEN** `home.example.com` was set to `198.51.0.10` at 10:00 and an update at 10:05 sends `2a01:4f8::1` only
- **THEN** the history shows `198.51.0.10` and `2a01:4f8::1`, IPv4 first, with last update 10:05

#### Scenario: One family updated again
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` and an update sends `198.51.0.20` only
- **THEN** the history shows `198.51.0.20` and `2a01:4f8::1`, and not `198.51.0.10`

#### Scenario: Other family kept on nochg
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` and an update sends `2a01:4f8::1` only and answers `nochg`
- **THEN** the history still shows `198.51.0.10` and `2a01:4f8::1`

### Requirement: Failed updates in history
A `911` SHALL update the status and the time of the last update. It SHALL keep the stored address of every record that was not changed, and store the new address of a record that was changed before another record failed, setting the last change time; otherwise the last change time SHALL be kept. A `911` for an unusable address SHALL be recorded once the hostname passed validation and `ALLOWED_HOSTNAMES`. `nohost` and `notfqdn` SHALL NOT be recorded.

#### Scenario: Provider failure
- **WHEN** `home.example.com` was set to `198.51.0.10` and a later update fails with `911`
- **THEN** the history shows `198.51.0.10`, status `911`, the time of the failed update, and the earlier last change time

#### Scenario: Rejected hostname
- **WHEN** an update answers `nohost` or `notfqdn`
- **THEN** the history is unchanged

#### Scenario: Rejected address
- **WHEN** `home.example.com` is allowed, was set to `198.51.0.10`, and an update sends `myip=100.64.1.2`
- **THEN** the router gets `911`, and the history shows `198.51.0.10` with status `911`

#### Scenario: IPv4 changed, IPv6 failed
- **WHEN** `home.example.com` holds `198.51.0.10` and `2a01:4f8::1` since 10:00, and an update at 10:05 to `198.51.0.20` and `2a01:4f8::2` changes the A record and then fails on the AAAA record
- **THEN** the history shows `198.51.0.20` and `2a01:4f8::1` with status `911`, last update 10:05 and last change 10:05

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

### Requirement: Root leads to the status page
`GET /` SHALL answer HTTP 302 with the relative location `status`, without authentication and without calling the provider. Other methods on `/` SHALL get HTTP 405; other paths below `/` stay HTTP 404.

#### Scenario: Browser opens the bare address
- **WHEN** a client without credentials sends `GET /`
- **THEN** the response is HTTP 302 with `Location: status`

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

### Requirement: Failure reasons
Every recorded `911` SHALL carry exactly one reason from this list, each with a fixed message: `address_not_public`, `address_invalid`, `client_address_unknown`, `credentials_rejected`, `rate_limited`, `zone_not_found`, `timeout`, `provider_unreachable`, `provider_error`. The status page and its JSON SHALL NOT show error texts from the provider.

#### Scenario: Provider message kept private
- **WHEN** the provider fails with an error whose text contains `customer 12345: invalid key`
- **THEN** the recorded reason is from the list and neither the page nor the JSON contains `12345` or `invalid key`

#### Scenario: Non-public address
- **WHEN** an update for an allowed hostname sends `myip=100.64.1.2`
- **THEN** the reason is `address_not_public`, and the message names `100.64.1.2` and that it is a carrier-grade NAT address

### Requirement: Record outcomes of a failed update
For a `911` that reached the provider, the last failure SHALL list each record of the update with its type, its address and its outcome: `changed`, `unchanged`, `failed` or `not attempted`.

#### Scenario: IPv4 changed, IPv6 failed
- **WHEN** an update changes the A record to `198.51.0.20` and then times out on the AAAA record `2a01:4f8::2`
- **THEN** the last failure has reason `timeout` and lists A `198.51.0.20` `changed` and AAAA `2a01:4f8::2` `failed`

#### Scenario: First record failed
- **WHEN** a dual-stack update fails on the A record
- **THEN** the last failure lists A `failed` and AAAA `not attempted`

### Requirement: Last failure kept until restart
The history SHALL keep the last failure of each hostname, with its time, until the server restarts, also after later successful updates.

#### Scenario: Success after failure
- **WHEN** `home.example.com` failed with `rate_limited` at 10:00 and was updated successfully at 10:05
- **THEN** the status is `good` and the last failure still shows `rate_limited` at 10:00

### Requirement: Last failure on the status page
The status page SHALL show the message of the last failure under the hostname, and for a failed dual-stack update each record's outcome in plain words (for example "IPv4 updated to 198.51.0.20; IPv6 2a01:4f8::2 failed"). While the last update failed this SHALL be prominent; after a later success it SHALL be shown as a small line with the time of the failure.

#### Scenario: Currently failing
- **WHEN** the last update of `home.example.com` changed IPv4 and failed on IPv6 with `timeout`
- **THEN** the page shows under `home.example.com` that IPv4 was updated, IPv6 failed, and the timeout message

### Requirement: Last failure in JSON
Each hostname entry of the JSON status SHALL have `last_failure`: null if none was recorded since the start, otherwise an object with `time`, `reason`, `message` and `records`, a list of objects with `type`, `address` and `result` (empty for a rejected address).

#### Scenario: Failure in JSON
- **WHEN** the last update of `home.example.com` changed the A record and failed on the AAAA record with `timeout`, and JSON is requested
- **THEN** its entry has `last_failure.reason` `timeout` and `last_failure.records` `[{"type":"A","address":"198.51.0.20","result":"changed"},{"type":"AAAA","address":"2a01:4f8::2","result":"failed"}]`

#### Scenario: No failure
- **WHEN** `home.example.com` has never failed since the start and JSON is requested
- **THEN** its entry has `"last_failure": null`
