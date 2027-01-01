# Home Assistant add-on

## Install

1. In Home Assistant, open Settings → Add-ons (called "Apps" in newer
   versions) → Add-on Store → ⋮ → Repositories and add
   `https://github.com/treestack/homeddns`.
2. Install **HomeDDNS**, fill in the Configuration tab and start it.

The add-on runs on amd64 and aarch64 systems. Its image is
`ghcr.io/treestack/homeddns-addon`: the same binary as the release archives,
and its version always equals the release version.

## Options

There is an option for every [setting](settings.md) except `PORT` and
`ADDON_OPTIONS_PATH`. The option name is the setting in lower case
(`auth_password` is `AUTH_PASSWORD`), and a non-empty option takes precedence
over an environment variable. Passwords, API keys and tokens are shown as
password fields. Each option has a description in the add-on's UI.

| Option | Default | Notes |
|---|---|---|
| `auth_username`, `auth_password` | `dyndns`, none | required; routers log in with them |
| `dns_provider` | `netcup_ccp` | `netcup_ccp`, `aws_route53` or `cloudflare` |
| `domain` | | zone for your hostnames |
| `allowed_hostnames` | | names routers may update; set it |
| `dns_ttl` | `60` | 30 to 86400 seconds |
| `trusted_proxies` | | set it when a reverse proxy is in front |
| `allow_private_ips` | off | accept non-public addresses |
| `ssl`, `certfile`, `keyfile` | off, `fullchain.pem`, `privkey.pem` | see below |
| `log_level` | `info` | `debug`, `info`, `warn`, `error` |
| `log_format` | `auto` | `auto`, `pretty`, `text`, `json` |
| `netcup_customer_number`, `netcup_api_key`, `netcup_api_password` | | [netcup](providers.md#netcup) |
| `aws_access_key_id`, `aws_secret_access_key`, `aws_session_token`, `aws_region`, `route53_zone_id` | | [Route53](providers.md#aws-route53) |
| `cloudflare_api_token`, `cloudflare_zone_id` | | [Cloudflare](providers.md#cloudflare) |

Secret options are written to the log with their value hidden.

## Network

The add-on publishes port 8053 on host port 8053. Change the host port under
the add-on's Network settings. It has no Ingress panel: routers reach it
directly. See [Reaching HomeDDNS](reaching.md) for the network setup, and
keep `myip` in the update URL, because routers inside your home network are
seen with a private address.

## HTTPS

With `ssl` on, the add-on serves HTTPS with a certificate from Home
Assistant's `/ssl` folder, for example from the Let's Encrypt add-on. The
folder is mounted read-only, and `certfile` and `keyfile` are file names in
it. The defaults `fullchain.pem` and `privkey.pem` work even if the private
key can only be read by root. If a file is missing, the add-on does not start
and the log names it.

When the Let's Encrypt add-on renews the certificate, HomeDDNS notices the
new files and serves them from the next connection on — you do not need to
restart the add-on. The log line `TLS certificate reloaded` records it. While
a renewal is half-written, HomeDDNS keeps the previous certificate and warns
instead of failing the connection.
