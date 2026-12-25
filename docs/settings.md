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
| `STATUS_USER_HEADER` | — | header from a trusted proxy that logs in to the status page, e.g. `Remote-User`; see [Behind an authenticating proxy](api.md#behind-an-authenticating-proxy). Not available in the add-on |
| `ALLOW_PRIVATE_IPS` | `false` | accept non-public addresses |
| `CLEANUP_STALE_RECORD` | `false` | after an update of one address family, delete the other family's record |
| `SSL` | `false` | serve HTTPS |
| `CERTFILE` | `/ssl/fullchain.pem` | certificate; relative paths are below `/ssl/` |
| `KEYFILE` | `/ssl/privkey.pem` | private key; relative paths are below `/ssl/` |
| `PORT` | `8053` | listen port; `--port` takes precedence |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `LOG_FORMAT` | `auto` | `auto` (pretty in a terminal, key-value text otherwise), `pretty`, `text`, or `json` |
| `SECRET_RELOAD_INTERVAL` | `10` | seconds between checks of the `*_FILE` secret files for changes; `0` turns reloading off, see [Secrets](secrets.md#reloading-rotated-secrets) |
| `ADDON_OPTIONS_PATH` | — | Home Assistant options file |


Secret settings (the passwords, keys and tokens) can also be given as a file
with `<NAME>_FILE`, for example `AUTH_PASSWORD_FILE=/run/secrets/password`;
see [Secrets](secrets.md).

## Precedence and validation

A setting is read from the Home Assistant options file first and then from
the environment. A non-empty option wins; an empty one falls through to the
environment. A missing, unreadable or invalid options file (anything but one
JSON object) is logged as a warning and ignored; no option from it is used.

The server refuses to start, with an error that names the setting, if

- `AUTH_USERNAME` or `AUTH_PASSWORD` is missing (also as a `_FILE` variant),
- a secret is given both directly and as a `_FILE`, or its file is missing
  or empty,
- `PORT` is not an integer from 1 to 65535, or `DNS_TTL` not a positive integer,
- `LOG_FORMAT` is not one of the allowed values, or `SECRET_RELOAD_INTERVAL` is not a non-negative integer,
- `ALLOW_PRIVATE_IPS`, `CLEANUP_STALE_RECORD` or `SSL` is not a boolean,
- `TRUSTED_PROXIES` contains an invalid entry,
- `DNS_PROVIDER` names an unknown provider (the error lists the ones in the
  build), or the provider's credentials are incomplete,
- `SSL=true` and the certificate or key file does not exist, or
- the port is already in use.

`homeddns update`, `version` and the help do not need `AUTH_USERNAME` and
`AUTH_PASSWORD`.

Details: booleans accept `true`, `1`, `false` or `0` in any capitalisation,
and empty means false; `DNS_PROVIDER` is not case-sensitive and defaults to `netcup_ccp`;
`DOMAIN` is lower-cased and loses a trailing dot; `CERTFILE` and `KEYFILE`
values that do not start with `/` are looked up in `/ssl/`. At startup, one
info line shows the provider, domain, port, TTL and TLS state, never a
secret.

On SIGINT or SIGTERM the server stops accepting connections, lets running
updates finish for up to 30 seconds and exits with status 0. Reading a request
may take at most 15 seconds.

## Logs

Logs go to standard output. In a terminal, the default format provides a
compact timestamp, colored severity and message with structured fields.
Set `NO_COLOR=1` to disable ANSI colors. Redirected and container logs use
key-value text by default, preserving the previous format. Set
`LOG_FORMAT=json` for newline-delimited structured logs (e.g. for Docker
or Kubernetes collectors), or `LOG_FORMAT=pretty` to select the compact
format explicitly. The Home Assistant configuration also offers a log format
option. `LOG_LEVEL=debug` includes additional diagnostics.

What is logged: each successful update and each `nochg` at info level with
hostname and addresses, rejected hostnames and addresses as warnings, provider
errors as errors. `LOG_LEVEL` also accepts `warning`, in any capitalisation;
`true` or `1` mean `debug`, any other unknown value means `info`. The server
logs `starting HomeDDNS` with its version at startup. Passwords, API keys,
customer numbers and AWS secrets are never logged at any level; options with
`password`, `secret`, `key`, `token`, `hash` or `customer_number` in their name
are shown with the value hidden. Colors are only used on a terminal and never
with `NO_COLOR` set or `TERM=dumb`.
