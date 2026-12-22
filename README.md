# HomeDDNS

Self-hosted DynDNS server for your home network. Routers and other dyndns2
clients (inadyn, UniFi, Fritz!Box) update A/AAAA records of a domain you
already own, through that domain's DNS provider.

Inspired by markussiebert's original HomeDDNS.

Supported DNS providers: `netcup_ccp` (netcup CCP API) and `aws_route53` (AWS Route53).

## Usage

```sh
homeddns                                  # same as "homeddns server"
homeddns server [--port N]                # run the DynDNS server
homeddns update <hostname> [--type A|AAAA] # set a record to this machine's public address
homeddns version                          # print the version
homeddns --list-providers                 # list the providers in this build
```

`update` looks up the machine's public IPv4 or IPv6 address at ipify.org,
uses `DOMAIN` as the zone and exits. Errors exit with status 1, command line
mistakes with status 2.

### Update requests

```sh
# dyndns2 style
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10"
# dual stack
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10"
# path style (UniFi custom provider); without myip the client's address is used
curl -u dyndns:password "https://dyndns.example.com/home.example.com"
```

- `myip` takes an IPv4 or IPv6 address, `myipv6` an IPv6 address. Without
  either, the address the client connects from is used (IPv4 sets A, IPv6
  sets AAAA).
- Private, CGNAT, link-local, loopback, multicast and documentation
  addresses are rejected unless `ALLOW_PRIVATE_IPS=true`.
- Wildcards work: `hostname=*.example.com` (or `/%2A.example.com`).
- `GET /health` answers `OK` without authentication.

### Responses

| Response | HTTP | Meaning |
|---|---|---|
| `good <addresses>` | 200 | at least one record changed |
| `nochg <addresses>` | 200 | records already had these addresses |
| `notfqdn` | 200 | hostname missing or invalid |
| `nohost` | 403 | hostname not in `ALLOWED_HOSTNAMES` |
| `911` | 200 | invalid or non-public address, or DNS provider error (then with addresses) |
| — | 401 | missing or wrong credentials |
| — | 429 | 10 failed logins from this client within 15 minutes; `Retry-After: 900` |
| — | 405 | method other than GET |

The path style endpoint answers only the status word, without addresses.
If a dual-stack update changes one record and fails on the other, the
answer is `911` so the client retries; the log names both records.

## Settings

Settings come from environment variables. When `ADDON_OPTIONS_PATH` points
to a Home Assistant `options.json`, its non-empty values take precedence
(`auth_password` there is `AUTH_PASSWORD` here).

| Setting | Default | Description |
|---|---|---|
| `AUTH_USERNAME` | required for `server` | Basic Auth username |
| `AUTH_PASSWORD` | required for `server` | Basic Auth password (plain text) |
| `DNS_PROVIDER` | `netcup_ccp` | provider name; `route53` is an alias for `aws_route53` |
| `DOMAIN` | — | zone for hostnames within it; otherwise the zone comes from the Public Suffix List. Required for `update` |
| `ALLOWED_HOSTNAMES` | all | comma-separated hostnames; `*.suffix` allows every name below `suffix` |
| `DNS_TTL` | `60` | record TTL in seconds (positive) |
| `TRUSTED_PROXIES` | — | comma-separated CIDRs/addresses whose `X-Forwarded-For` is trusted |
| `ALLOW_PRIVATE_IPS` | `false` | accept non-public addresses |
| `CLEANUP_STALE_RECORD` | `false` | after an update of one address family, delete the other family's record |
| `SSL` | `false` | serve HTTPS |
| `CERTFILE` | `/ssl/fullchain.pem` | certificate; relative paths are below `/ssl/` |
| `KEYFILE` | `/ssl/privkey.pem` | private key; relative paths are below `/ssl/` |
| `PORT` | `8053` | listen port; `--port` takes precedence |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `ADDON_OPTIONS_PATH` | — | Home Assistant options file |

Booleans accept `true` or `1`.

### netcup

| Setting | Description |
|---|---|
| `NETCUP_CUSTOMER_NUMBER` | customer number |
| `NETCUP_API_KEY` | API key (CCP → Stammdaten → API) |
| `NETCUP_API_PASSWORD` | API password |

Missing values are read from `~/.homeddns/netcup_credentials`:

```ini
customer_number = 12345
api_key = ...
api_password = ...
```

netcup sets TTLs per zone, so `DNS_TTL` has no effect with this provider.

### AWS Route53

Set `DNS_PROVIDER=aws_route53` (or `route53`). Credentials come from the
standard AWS chain: environment, `~/.aws`, IRSA/web identity, instance or
container roles. These settings, also accepted from the Home Assistant
options, take precedence:

| Setting | Description |
|---|---|
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | static access keys (both needed) |
| `AWS_SESSION_TOKEN` | session token for temporary keys |
| `AWS_REGION` | SDK region; Route53 is global, default `us-east-1` |
| `ROUTE53_ZONE_ID` | use this hosted zone for every update and skip zone discovery (`/hostedzone/` prefix allowed) |

Without `ROUTE53_ZONE_ID`, the zone of a hostname is the public hosted zone
with the longest matching name, so a delegated `dyn.example.com` zone wins
over `example.com`. Private zones are ignored. Records get `DNS_TTL`; an
update replaces a multi-value record set with the single new address. Alias
and routing-policy records are never changed.

IAM policy with zone discovery:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": "route53:ListHostedZones", "Resource": "*" },
    {
      "Effect": "Allow",
      "Action": ["route53:ListResourceRecordSets", "route53:ChangeResourceRecordSets"],
      "Resource": "arn:aws:route53:::hostedzone/*"
    }
  ]
}
```

With `ROUTE53_ZONE_ID`, `ListHostedZones` is not needed and the resource can
be the single zone, e.g. `arn:aws:route53:::hostedzone/Z0123456789ABC`. The
condition key `route53:ChangeResourceRecordSetsNormalizedRecordNames` can
restrict the names further.

On EKS, use IRSA: annotate the pod's service account with
`eks.amazonaws.com/role-arn` for a role with the policy above; no keys are
needed.

## Development

All tasks run through [mise](https://mise.jdx.dev/), which also installs the
pinned Go version:

```sh
mise install        # install the toolchain
mise run test       # run all tests
mise run test:tags  # test the single-provider build variants
ROUTE53_TEST_HOSTNAME=ddns-test.example.com mise run test:route53
                    # live check against your Route53 zone (unused hostname; cleans up)
mise run build      # build ./homeddns (static, version "dev")
mise run run        # run the server with settings from the environment
```

Set `VERSION` to stamp a version into the binary (`VERSION=1.0.0 mise run build`)
and `TAGS` to build with a single provider (`TAGS=single_provider,netcup_ccp` or
`TAGS=single_provider,aws_route53`). A netcup-only build does not contain the
AWS SDK and is about 5 MB smaller.

### Adding a provider

1. Create `internal/provider/<name>/` implementing `provider.Provider` and
   calling `provider.Register("<name>", factory)` from `init`. Read settings
   only through the `provider.Settings` passed to the factory.
2. Run `providertest.RunContract` against it in its tests.
3. Add `provider_<name>.go` in the repository root (package `main`) with
   `//go:build !single_provider || <name>` and a blank import of the package.

## License

MIT, see [LICENSE](LICENSE).
