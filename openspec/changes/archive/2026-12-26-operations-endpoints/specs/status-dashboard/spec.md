## ADDED Requirements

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
