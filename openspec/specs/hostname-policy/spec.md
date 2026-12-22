# hostname-policy Specification

## Purpose

Decides which hostname a request refers to, whether it is valid and allowed, and which DNS zone it belongs to.

## Requirements

### Requirement: Hostname normalisation
The requested hostname SHALL be lower-cased, a URL-encoded asterisk (`%2a`, `%2A`) SHALL be decoded to `*`, and one trailing dot SHALL be removed before any further check.

#### Scenario: Mixed case and trailing dot
- **WHEN** the request names `Home.Example.COM.`
- **THEN** the hostname `home.example.com` is used

### Requirement: Hostname validation
A hostname SHALL be valid only if it has at least two labels, each label is 1 to 63 characters of letters, digits and hyphens not starting or ending with a hyphen, the whole name is at most 253 characters, and `*` appears only as the complete first label. Invalid hostnames SHALL be answered with `notfqdn`.

#### Scenario: Single label
- **WHEN** the request names `home`
- **THEN** the response is `notfqdn`

#### Scenario: Invalid characters
- **WHEN** the request names `ho_me.example.com`
- **THEN** the response is `notfqdn`

#### Scenario: Misplaced wildcard
- **WHEN** the request names `a.*.example.com`
- **THEN** the response is `notfqdn`

#### Scenario: Valid wildcard
- **WHEN** the request names `*.example.com`
- **THEN** the hostname is accepted

### Requirement: Zone from configured domain
When `DOMAIN` is set and the hostname equals it or ends with `.` followed by it, the zone SHALL be `DOMAIN`.

#### Scenario: Delegated subzone
- **WHEN** `DOMAIN` is `dyn.example.com` and the hostname is `home.dyn.example.com`
- **THEN** the zone is `dyn.example.com` and the relative name is `home`

#### Scenario: Hostname outside the configured domain
- **WHEN** `DOMAIN` is `dyn.example.com` and the hostname is `home.other.org`
- **THEN** the zone is determined from the Public Suffix List

### Requirement: Zone from the Public Suffix List
Otherwise the zone SHALL be the registrable domain of the hostname according to the Public Suffix List. A hostname that is itself a public suffix SHALL be answered with `notfqdn`.

#### Scenario: Multi-label public suffix
- **WHEN** `DOMAIN` is unset and the hostname is `home.example.co.uk`
- **THEN** the zone is `example.co.uk`

#### Scenario: Public suffix as hostname
- **WHEN** the hostname is `co.uk`
- **THEN** the response is `notfqdn`

#### Scenario: Zone apex
- **WHEN** the hostname is `example.com`
- **THEN** the zone is `example.com` and the record is the zone apex

### Requirement: Hostname allowlist
`ALLOWED_HOSTNAMES` SHALL be a comma-separated list of hostnames and `*.suffix` patterns. Entries SHALL be trimmed, lower-cased and stripped of one trailing dot; empty entries SHALL be ignored. A hostname not matched by any entry SHALL be answered with `nohost` and HTTP 403.

#### Scenario: Not listed
- **WHEN** `ALLOWED_HOSTNAMES` is `home.example.com` and the request names `nas.example.com`
- **THEN** the response is HTTP 403 with `nohost`

### Requirement: Exact allowlist entries
An entry without a leading `*.` SHALL match only the identical hostname.

#### Scenario: Exact match
- **WHEN** `ALLOWED_HOSTNAMES` is `home.example.com` and the request names `HOME.example.com`
- **THEN** the hostname is allowed

### Requirement: Pattern allowlist entries
An entry `*.suffix` SHALL match every hostname at any depth below `suffix`, including the literal wildcard name `*.suffix`, but not `suffix` itself.

#### Scenario: Deep subdomain
- **WHEN** `ALLOWED_HOSTNAMES` is `*.dyn.example.com` and the request names `a.b.dyn.example.com`
- **THEN** the hostname is allowed

#### Scenario: Suffix itself
- **WHEN** `ALLOWED_HOSTNAMES` is `*.dyn.example.com` and the request names `dyn.example.com`
- **THEN** the response is `nohost`

#### Scenario: Wildcard record
- **WHEN** `ALLOWED_HOSTNAMES` is `*.dyn.example.com` and the request names `*.dyn.example.com`
- **THEN** the hostname is allowed

### Requirement: Empty allowlist
When `ALLOWED_HOSTNAMES` is empty or unset, every valid hostname SHALL be allowed, and the server SHALL log a warning at startup that authenticated clients can update any hostname.

#### Scenario: No allowlist
- **WHEN** the server starts without `ALLOWED_HOSTNAMES`
- **THEN** a warning is logged and requests for any valid hostname are processed
