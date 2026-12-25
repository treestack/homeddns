# Troubleshooting

Look at the log first (`docker logs homeddns`, the add-on's Log tab,
`journalctl -u homeddns`); `LOG_LEVEL=debug` shows more.

| Symptom | Cause and fix |
|---|---|
| `401` | Username or password wrong. Check for spaces or quotes copied into the router. |
| `429` | Too many failed logins from this address; wait 15 minutes after fixing the password. |
| `nohost` | The hostname is not in `ALLOWED_HOSTNAMES`; add it or a `*.` pattern. |
| `notfqdn` | The hostname is missing, or the router did not replace its placeholder (check the update URL). |
| `911`, log says the address is not public | HomeDDNS got a private or CGNAT address: the router reaches it inside the LAN without sending `myip`, or the connection has no public IPv4 (see [Reaching HomeDDNS](reaching.md)). |
| `911`, log shows a provider error | Wrong credentials, or the zone is not found: check `DOMAIN`, the Route53 zone ID or IAM policy (`AccessDenied` names the missing action), the Cloudflare token's permissions and zone ID, or that the zone is managed at netcup. |
| A hostname is missing on `/status` | No update reached the DNS provider for it since the last restart, or it was rejected (see the log). |
| Router reports success, but DNS shows the old address | Resolvers cache the old record until its TTL runs out; ask the provider's name server directly: `dig home.example.com @<name server>`. |
| The server does not start | The log names the missing setting, e.g. `AUTH_PASSWORD` or the provider credentials. |
| `911`, log mentions the rate limit | netcup rejected the call because of its API rate limit; HomeDDNS does not retry. Lower the update frequency of your router. |
| `405` | The update endpoints only accept `GET`; check the client's request method. |
| The server stops with `TRUSTED_PROXIES`, `PORT` or a certificate file in the error | An invalid setting, see [Settings](settings.md#precedence-and-validation). |
| The router's address is blocked after changing the password | Wait out the 15-minute window; see [Failed logins](security.md#failed-logins). |
| The log says `secrets not reloaded` | A `*_FILE` secret changed, but a file is missing or empty or the provider could not be created from the new values. The old credentials stay in use; fix the file named in the log, it is applied at the next check ([Secrets](secrets.md#reloading-rotated-secrets)). |
| `911` after a secret rotation | The new credentials were applied (see `reloaded secrets` in the log) but the DNS provider rejects them. Put working credentials into the file; they are applied automatically. |
| A rotated secret is not picked up | Only secrets given as `*_FILE` are reloaded, and only if `SECRET_RELOAD_INTERVAL` is not `0`. A Kubernetes Secret mounted with `subPath` is never updated; mount the whole volume. |
