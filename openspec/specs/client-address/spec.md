# client-address Specification

## Purpose

Determines which IP addresses an update sets: explicit `myip` / `myipv6` values or the client's own address, resolved safely behind reverse proxies, and rejects addresses that cannot be public DynDNS targets.

## Requirements

### Requirement: Explicit addresses
`myip` SHALL accept an IPv4 or IPv6 address and `myipv6` an IPv6 address. Each SHALL determine the record of its address family.

#### Scenario: IPv6 in myip
- **WHEN** a request carries `myip=2a01:4f8::10`
- **THEN** the AAAA record is set to `2a01:4f8::10`

#### Scenario: IPv4 in myipv6
- **WHEN** a request carries `myipv6=198.51.0.10`
- **THEN** the response is `911`

### Requirement: One address per family
A request SHALL carry at most one address per family. Two addresses of the same family SHALL be answered with `911`.

#### Scenario: Two IPv6 addresses
- **WHEN** a request carries `myip=2a01:4f8::10&myipv6=2a01:4f8::20`
- **THEN** the response is `911` and no record is changed

### Requirement: Address parsing
Addresses SHALL be accepted with surrounding whitespace and with surrounding square brackets. IPv4-mapped IPv6 addresses SHALL be treated as IPv4. Addresses with a zone identifier and unparsable values SHALL be answered with `911`.

#### Scenario: Bracketed IPv6
- **WHEN** a request carries `myipv6=[2a01:4f8::10]`
- **THEN** the AAAA record is set to `2a01:4f8::10`

#### Scenario: IPv4-mapped address
- **WHEN** a request carries `myip=::ffff:198.51.0.10`
- **THEN** the A record is set to `198.51.0.10`

#### Scenario: Zone identifier
- **WHEN** a request carries `myipv6=fe80::1%eth0`
- **THEN** the response is `911`

### Requirement: Automatic address
When neither `myip` nor `myipv6` is given, the client address SHALL be used: an IPv4 client sets the A record, an IPv6 client the AAAA record.

#### Scenario: Client connects over IPv6
- **WHEN** a request without `myip` and `myipv6` comes from `2a01:4f8::10`
- **THEN** only the AAAA record is set, to `2a01:4f8::10`

### Requirement: Client address without trusted proxies
The client address SHALL be the address of the TCP peer, and `X-Forwarded-For` SHALL be ignored, unless the peer is a trusted proxy.

#### Scenario: Spoofed header
- **WHEN** an untrusted peer `198.51.0.10` sends `X-Forwarded-For: 203.0.0.5`
- **THEN** the client address is `198.51.0.10`

### Requirement: Trusted proxies
`TRUSTED_PROXIES` SHALL be a comma-separated list of CIDR prefixes and single addresses. An invalid entry SHALL fail startup with an error naming it.

#### Scenario: Invalid entry
- **WHEN** `TRUSTED_PROXIES` is `10.0.0.0/8,not-an-ip`
- **THEN** startup fails with an error naming `not-an-ip`

### Requirement: Forwarded client address
When the peer is a trusted proxy, the entries of all `X-Forwarded-For` headers SHALL be read from right to left, and the first entry that is not a trusted proxy SHALL be the client address. Entries MAY carry a port. If every entry is trusted, the leftmost entry SHALL be used; without entries, the peer.

#### Scenario: Client behind ingress
- **WHEN** `TRUSTED_PROXIES` is `10.0.0.0/8`, the peer is `10.0.0.2` and `X-Forwarded-For` is `203.0.0.5, 198.51.0.10`
- **THEN** the client address is `198.51.0.10`

#### Scenario: Unparsable entry
- **WHEN** the peer is trusted and the rightmost `X-Forwarded-For` entry is `garbage`
- **THEN** an update request without explicit addresses is answered with `911`

### Requirement: Public addresses only
Unless `ALLOW_PRIVATE_IPS` is enabled, addresses that cannot be public DynDNS targets SHALL be rejected with `911` and a warning naming the address and reason: loopback, unspecified, multicast, link-local, RFC 1918, `fc00::/7`, `100.64.0.0/10`, `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32` and `3fff::/20`.

#### Scenario: CGNAT address
- **WHEN** a request carries `myip=100.64.1.2`
- **THEN** the response is `911` and a warning naming `100.64.1.2` is logged

#### Scenario: Documentation prefix
- **WHEN** a request carries `myipv6=2001:db8::1`
- **THEN** the response is `911`

#### Scenario: Private address allowed
- **WHEN** `ALLOW_PRIVATE_IPS` is `true` and a request carries `myip=192.168.1.10`
- **THEN** the A record is set to `192.168.1.10`

### Requirement: Shared resolution
The same client address resolution SHALL be used for the automatic address and for the failed-login limit.

#### Scenario: Consistent address
- **WHEN** a request arrives through a trusted proxy for client `198.51.0.10`
- **THEN** both its automatic address and its failed-login bucket are `198.51.0.10`
