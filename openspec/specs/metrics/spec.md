# metrics Specification

## Purpose

Exposes the state HomeDDNS already tracks as Prometheus metrics, so that a router that stopped updating or a failing provider can be alerted on.

## Requirements

### Requirement: Metrics endpoint
`GET /metrics` SHALL answer HTTP 200 with the Prometheus text exposition format (`Content-Type: text/plain; version=0.0.4; charset=utf-8`), each metric preceded by `# HELP` and `# TYPE` lines. HEAD SHALL be allowed; other methods SHALL get HTTP 405.

#### Scenario: Scrape
- **WHEN** an authenticated client sends `GET /metrics`
- **THEN** the response is HTTP 200 with that content type and contains `# TYPE homeddns_build_info gauge`

#### Scenario: Wrong method
- **WHEN** an authenticated client sends `POST /metrics`
- **THEN** the response is HTTP 405

### Requirement: Per-hostname metrics
For every hostname in the status history, `/metrics` SHALL report the gauges `homeddns_last_update_timestamp_seconds`, `homeddns_last_update_success` (1 after `good` or `nochg`, 0 after `911`) and, once a change was seen, `homeddns_last_change_timestamp_seconds`, each with the label `hostname`. Label values SHALL be escaped as the format requires.

#### Scenario: Successful update
- **WHEN** `home.example.com` was updated with result `good` at 2026-12-26 12:00:00 UTC
- **THEN** `/metrics` contains `homeddns_last_update_timestamp_seconds{hostname="home.example.com"} 1798286400` and `homeddns_last_update_success{hostname="home.example.com"} 1`

#### Scenario: Failed update
- **WHEN** the last update of `home.example.com` ended with `911`
- **THEN** `/metrics` contains `homeddns_last_update_success{hostname="home.example.com"} 0`

#### Scenario: No change seen yet
- **WHEN** `home.example.com` has only had `nochg` results since the server started
- **THEN** `/metrics` contains no `homeddns_last_change_timestamp_seconds` series for it

### Requirement: Update counter
`homeddns_updates_total` SHALL count update responses since the server started, with the label `result` set to the response word (`good`, `nochg`, `notfqdn`, `nohost` or `911`). Requests rejected with 401, 405 or 429 SHALL NOT be counted.

#### Scenario: Counted results
- **WHEN** the server answered one update with `good` and two with `nohost`
- **THEN** `/metrics` contains `homeddns_updates_total{result="good"} 1` and `homeddns_updates_total{result="nohost"} 2`

### Requirement: Login counters
`homeddns_failed_logins_total` SHALL count failed logins and `homeddns_blocked_requests_total` requests answered with 429, on all protected endpoints, since the server started.

#### Scenario: Failed login counted
- **WHEN** a client sends a wrong password to `/nic/update` once
- **THEN** `/metrics` contains `homeddns_failed_logins_total 1`

### Requirement: Build and start metrics
`/metrics` SHALL report `homeddns_build_info{version="<version>"} 1`, using the value `homeddns version` prints, and `homeddns_start_time_seconds` with the server start as Unix time.

#### Scenario: Build info
- **WHEN** a server built as version `0.6.1` is scraped
- **THEN** `/metrics` contains `homeddns_build_info{version="0.6.1"} 1`
