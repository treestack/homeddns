# Troubleshooting

Look at the log first (`docker logs homeddns`, the add-on's Log tab,
`journalctl -u homeddns`); `LOG_LEVEL=debug` shows more.

| Symptom | Cause and fix |
|---|---|
| `401` | Username or password wrong. Check for spaces or quotes copied into the router. |
| `429` | Too many failed logins from this address; wait 15 minutes after fixing the password. |
| `nohost` | The hostname is not in `ALLOWED_HOSTNAMES`; add it or a `*.` pattern. |
| `notfqdn` | The hostname is missing, or the router did not replace its placeholder (check the update URL). |
| `911` | Open `/status`: the hostname shows the reason, see [Why an update failed](#why-an-update-failed) below. |
| A hostname is missing on `/status` | No update for it since the last restart, or it was answered `nohost` or `notfqdn` (see the log). |
| Router reports success, but DNS shows the old address | Resolvers cache the old record until its TTL runs out; ask the provider's name server directly: `dig home.example.com @<name server>`. |
| The server does not start | The log names the missing setting, e.g. `AUTH_PASSWORD` or the provider credentials. |
| `405` | The update endpoints only accept `GET`; check the client's request method. |
| The server stops with `TRUSTED_PROXIES`, `PORT` or a certificate file in the error | An invalid setting, see [Settings](settings.md#precedence-and-validation). |
| A changed `*_FILE` secret has no effect | Secret files are read at startup only; restart HomeDDNS ([Rotating secrets](secrets.md#rotating-secrets)). |
| The router's address is blocked after changing the password | Wait out the 15-minute window; see [Failed logins](security.md#failed-logins). |

## Why an update failed

The status page and its JSON show one of these reasons for a `911`. The log
line from the same moment has the provider's own error message.

| Reason | What to check |
|---|---|
| `address_not_public` | HomeDDNS got a private or CGNAT address: the router reaches it inside the LAN without sending `myip`, or the connection has no public IPv4 (see [Reaching HomeDDNS](reaching.md)). |
| `address_invalid` | The router sent something that is not an address, an IPv4 address in `myipv6`, or two addresses of one family; check the update URL's placeholders. A router that only fills in its IPv4 address cannot send `myipv6`; see [When the router can't send its IPv6 address](reaching.md#when-the-router-cant-send-its-ipv6-address). |
| `client_address_unknown` | No `myip` was sent and the client's address could not be read, usually a malformed `X-Forwarded-For` from a proxy in `TRUSTED_PROXIES`. |
| `credentials_rejected` | The provider refused the credentials or the token lacks permission: the netcup customer number, API key and password; the Route53 IAM policy (`AccessDenied` in the log names the action); the Cloudflare token's DNS edit permission for the zone. |
| `rate_limited` | The provider's API limit was reached; HomeDDNS does not retry. Lower the update frequency of your router. |
| `zone_not_found` | The provider has no zone for the hostname, or Route53 has several public hosted zones of the same name and the log says so (`public hosted zones named … set ROUTE53_ZONE_ID`): check `DOMAIN`, the Route53 zone ID or hosted zones, or the Cloudflare zone ID. For netcup this shows as `provider_error`. |
| `timeout` | The provider did not answer within 30 seconds; usually temporary. |
| `provider_unreachable` | No connection to the provider's API: DNS resolution or outgoing HTTPS from HomeDDNS (a NetworkPolicy or firewall restricting egress). |
| `provider_error` | Anything else the provider reported, including an unknown domain at netcup; see the log line. |
