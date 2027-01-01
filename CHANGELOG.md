# Changelog

All notable changes to HomeDDNS are listed here, newest first. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions
follow [Semantic Versioning](https://semver.org/); before 1.0, a minor
version may contain breaking changes.

## [Unreleased]

## [0.10.0] - 2027-01-01

### Changed

- **Breaking:** with AWS Route53, setting only one of `AWS_ACCESS_KEY_ID` and
  `AWS_SECRET_ACCESS_KEY` (or their `_FILE` variants) now stops the server at
  startup with an error naming the missing one. Before, HomeDDNS silently used
  the standard AWS credential chain instead — the environment, `~/.aws`, an
  instance or pod role — and signed its requests with credentials you did not
  choose. Set both, or neither if you want the chain (IRSA, instance roles).

### Removed

- **Breaking:** the setting `CLEANUP_STALE_RECORD` and the add-on option
  `cleanup_stale_record` are gone, and HomeDDNS no longer deletes the record
  of the other address family. An update of one address family deleted the
  other family's record, so a router that sends IPv4 and IPv6 in separate
  requests, or two updaters for the two families, deleted each other's
  records. A leftover setting is ignored. If
  your connection lost an address family for good, delete its old record by
  hand at your DNS provider.

### Fixed

- An update request with a parameter that cannot be decoded (for example
  `myip=%zz`), or with `hostname`, `myip` or `myipv6` given more than once,
  is now answered with `911` and changes no record. Before, HomeDDNS ignored
  the broken value and could update the wrong address, for example the
  client's own. If your router now gets `911`, check that it URL-encodes all
  parameters.
- At netcup, a hostname with several A (or AAAA) records kept the old address
  in all but the first one forever. An update now keeps one record with the new
  address and removes the others. Cloudflare and Route53 already did this.
- Two updates of the same hostname at the same time, for example a router
  retrying while its first request was still running, could create two records
  at netcup or Cloudflare. Updates of one hostname now run one after another.
- A router that sends IPv4 and IPv6 in separate requests no longer loses an
  address on `/status`: the page and its JSON kept only the family of the last
  request and alternated between the A and the AAAA address, although both
  records existed. An update now replaces only the addresses of the families
  it carries.
- An IPv6 record that holds the current address in another spelling (for
  example `2a01:4f8:0:0:0:0:0:10` instead of `2a01:4f8::10`, as some DNS
  services return it or as you may have typed it by hand) is no longer
  rewritten on every update at netcup and Route53. Such an update now answers
  `nochg`, leaves the last-change time alone and saves an API call.
- With AWS Route53 and several public hosted zones of the same name, HomeDDNS
  used whichever the API listed first. If that was not the zone your registrar
  delegates to, every update reported success while the hostname kept
  resolving to the old address. Such an update now fails with
  `zone_not_found`, and the log names the zone IDs it found; set
  `ROUTE53_ZONE_ID` to the one to use.
- A renewed TLS certificate is used without restarting HomeDDNS. The
  certificate and key were read once at startup, so after the Home Assistant
  Let's Encrypt add-on (or cert-manager, or any ACME client) renewed the
  files, HomeDDNS kept serving the old certificate until it expired and
  routers that check it stopped updating. Replaced files are now picked up
  for the connections that follow; a half-written renewal keeps the previous
  certificate and logs a warning.

## [0.9.1] - 2026-12-27

### Fixed

- The status page no longer breaks "updated … ago" or "changed … ago" across
  two lines next to a long IPv6 address, and on phones the addresses shrink
  to fit on one line instead of wrapping. The page is also a little wider.

## [0.9.0] - 2026-12-27

### Added

- Opening the server's bare address (`/`) in a browser redirects to the
  status page.

### Removed

- **Breaking:** the path-style update endpoint (`GET /<hostname>`, for
  example `/home.example.com`) is gone; such requests now get HTTP 404.
  Point your router at `/nic/update?hostname=<hostname>` instead; see
  [Router setup](docs/routers.md).

## [0.8.0] - 2026-12-26

### Added

- `/status` shows why the last update of a hostname failed, and its JSON
  has a new `last_failure` field: a reason from a fixed list (for example
  `credentials_rejected`, `rate_limited`, `timeout` or `address_not_public`),
  a fixed message and, for dual-stack updates, what happened to each record.
  The provider's own error message stays in the log. Routers still get a
  plain `911`.

### Changed

- A `911` for an unusable address (private, CGNAT, invalid) now appears on
  `/status` for hostnames allowed by `ALLOWED_HOSTNAMES`, so
  `homeddns_last_update_success` also turns 0 in that case.
- If one record of a dual-stack update changed before the other failed, the
  status page shows the changed record's new address instead of the old one,
  and the change time (`last_change`,
  `homeddns_last_change_timestamp_seconds`) moves to that update.

## [0.7.1] - 2026-12-26

### Fixed

- A data race when `/metrics` was scraped by several clients at the same
  time.

## [0.7.0] - 2026-12-26

### Added

- The status page shows the running HomeDDNS version in its footer.
- `/metrics` in the Prometheus format, behind the update credentials: last
  update, success and last change per hostname, update results, failed logins,
  blocked requests and the version. The docs include a scrape configuration
  and alerts for a router that has gone quiet or whose last update failed.
- `/status` answers JSON when asked for `application/json`, for scripts,
  Uptime Kuma or a Home Assistant `rest` sensor. Browsers still get the page.
- `homeddns health` checks that the local server answers, and the container
  image uses it as its health check, so `docker ps` shows the container as
  healthy. Set the port with `PORT` rather than `server --port` for the check
  to find it.
- Kubernetes: an optional kustomize component
  `deploy/kubernetes/components/network-policy` that lets only the ingress
  controller's namespace reach HomeDDNS.

### Removed

- **Breaking:** the netcup provider no longer reads
  `~/.homeddns/netcup_credentials`. Set `NETCUP_CUSTOMER_NUMBER`,
  `NETCUP_API_KEY` and `NETCUP_API_PASSWORD`, or put each value in a file and
  name it with the matching `_FILE` setting (for example
  `NETCUP_API_KEY_FILE=/run/secrets/netcup_api_key`). Without them, the server
  stops at startup with an error naming the settings.
- **Breaking:** changed `*_FILE` secret files are no longer applied while
  the server runs, and the setting `SECRET_RELOAD_INTERVAL` is gone (a value
  left in the environment is ignored). Restart HomeDDNS after rotating a
  secret, on Kubernetes with `kubectl rollout restart deployment/homeddns` or
  a controller such as Reloader. For short-lived AWS credentials, use the AWS
  SDK's credential chain (IRSA, instance roles), which renews them itself.

## [0.6.1] - 2026-12-26

### Added

- Documentation: logging in to the status page with Keycloak through
  oauth2-proxy and Traefik.

### Fixed

- Documentation: the Authelia example for the status page pointed at port
  8053 instead of the Service port 80.

### Security

- The failed-login limit counts IPv6 clients per /64 network instead of per
  address, so a client can no longer get around it by using a new address
  for every guess. IPv6 clients in the same /64, usually one home network,
  now share a counter. The limiter tracks at most 4096 clients, which also
  keeps the work per failed login small during a flood.
- `STATUS_USER_HEADER` is accepted only when the request path is literally
  `/status`. Before, a percent-encoded spelling such as `/%73tatus` also
  reached the status page, and a reverse proxy that did not match it to its
  `/status` login route could pass a client's own header through. Also
  remove the header on your proxy's other routes to HomeDDNS; the Traefik
  examples in the docs now show how.

## [0.6.0] - 2026-12-26

### Added

- Secret settings (passwords, keys and tokens) can be read from a file with
  `<NAME>_FILE`, for example `AUTH_PASSWORD_FILE=/run/secrets/password`.
- Changed secret files are applied without a restart, both the update
  credentials and the provider credentials. `SECRET_RELOAD_INTERVAL` sets how
  often they are checked (default 10 seconds, `0` turns reloading off).
- `STATUS_USER_HEADER` lets an authenticating reverse proxy (for example
  Traefik `forwardAuth` with oauth2-proxy, Authelia or Authentik) log you in
  to the status page instead of Basic Auth. The header is honoured only from
  `TRUSTED_PROXIES` and never on the update endpoints.
- User documentation on [Read the Docs](https://homeddns.readthedocs.io/).

### Changed

- **Breaking:** `ALLOW_PRIVATE_IPS`, `CLEANUP_STALE_RECORD` and `SSL` accept
  only `true`, `1`, `false`, `0` (any capitalisation) or an empty value. Any
  other value, such as `yes` or `off`, now stops the server with an error
  instead of silently meaning false. Home Assistant add-on options are not
  affected.

## [0.5.0] - 2026-12-23

### Added

- Status page at `/status`: per hostname, the current addresses, the result
  of the last update and when it was last updated and changed. The history is
  kept in memory.

## [0.4.0] - 2026-12-23

### Added

- Cloudflare DNS provider, also in the Home Assistant add-on.

## [0.3.0] - 2026-12-23

### Added

- `LOG_FORMAT` with `auto`, `pretty`, `text` and `json` output, also as an
  add-on option.
- `homeddns help`, a startup line with the version, and the effective port in
  the configuration summary.

### Fixed

- Server flags such as `--port` work without the `server` command.
- `/nic/update/` with a trailing slash, as some routers send it, is accepted.

## [0.2.0] - 2026-12-22

### Added

- Home Assistant add-on.
- Kubernetes manifests: a kustomize base with netcup and Route53 overlays.

### Fixed

- An options file with data after the JSON object is treated as invalid.
- netcup: a request that times out no longer waits for the session.
- Route53: removing one value from a record set with several values is
  atomic.

## [0.1.0] - 2026-12-22

### Added

- First release: dyndns2 and path-style update endpoints with Basic Auth and
  a failed-login limit, A and AAAA records, hostname allowlist,
  proxy-aware client address, optional TLS, and the netcup and AWS Route53
  providers.
- `homeddns update` for one-off updates from the command line.
- Static binaries, signed container images, SBOMs and checksums.

[Unreleased]: https://github.com/treestack/homeddns/compare/v0.10.0...HEAD
[0.10.0]: https://github.com/treestack/homeddns/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/treestack/homeddns/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/treestack/homeddns/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/treestack/homeddns/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/treestack/homeddns/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/treestack/homeddns/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/treestack/homeddns/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/treestack/homeddns/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/treestack/homeddns/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/treestack/homeddns/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/treestack/homeddns/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/treestack/homeddns/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/treestack/homeddns/releases/tag/v0.1.0
