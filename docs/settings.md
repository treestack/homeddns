# Settings

Settings come from environment variables. When `ADDON_OPTIONS_PATH` points
to a Home Assistant `options.json`, its non-empty values take precedence
(`auth_password` there is `AUTH_PASSWORD` here). Provider settings are
listed under [Provider setup](providers.md).

| Setting | Default | Description |
|---|---|---|
| `AUTH_USERNAME` | required for `server` | Basic Auth username |
| `AUTH_PASSWORD` | required for `server` | Basic Auth password (plain text) |
| `DNS_PROVIDER` | `netcup_ccp` | `netcup_ccp`, `aws_route53` (alias `route53`) or `cloudflare` |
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
| `LOG_FORMAT` | `auto` | `auto` (pretty in a terminal, key-value text otherwise), `pretty`, `text`, or `json` |
| `ADDON_OPTIONS_PATH` | — | Home Assistant options file |

Booleans accept `true` or `1`.

## Logs

Logs go to standard output. In a terminal, the default format provides a
compact timestamp, colored severity and message with structured fields.
Set `NO_COLOR=1` to disable ANSI colors. Redirected and container logs use
key-value text by default, preserving the previous format. Set
`LOG_FORMAT=json` for newline-delimited structured logs (e.g. for Docker
or Kubernetes collectors), or `LOG_FORMAT=pretty` to select the compact
format explicitly. The Home Assistant configuration also offers a log format
option. `LOG_LEVEL=debug` includes additional diagnostics.
