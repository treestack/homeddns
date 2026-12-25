# Update API

```sh
# dyndns2 style
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10"
# dual stack
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10"
# path style; without myip the client's address is used
curl -u dyndns:password "https://dyndns.example.com/home.example.com"
```

- `myip` takes an IPv4 or IPv6 address, `myipv6` an IPv6 address. Without
  either, the address the client connects from is used (IPv4 sets A, IPv6
  sets AAAA).
- Private, CGNAT, link-local, loopback, multicast and documentation
  addresses are rejected unless `ALLOW_PRIVATE_IPS=true`; see
  [How it works](how-it-works.md#addresses) for the rules.
- Wildcards work: `hostname=*.example.com` (or `/%2A.example.com`), if `ALLOWED_HOSTNAMES` allows them.
- Only `GET` is accepted on the update endpoints; other methods get `405`.
- `/nic/update/` with a trailing slash works like `/nic/update`, for routers that send it.
- In the path style, every path except `/health`, `/status` and `/nic/update` is taken as the hostname. `GET /` has no hostname and answers `notfqdn`.
- `GET /health` answers `OK` for any method, without authentication and without calling the DNS provider.

## Status page

Open `https://dyndns.example.com/status` in a browser and log in with the
update credentials. It lists every hostname updated since the server
started: its current addresses, whether the last update changed the
records, was already up to date or failed, and when the hostname was last
updated and last changed. The page refreshes every minute.

The history is kept in memory only: after a restart the page is empty until
each router sends its next update. Requests rejected before reaching the
DNS provider (`nohost`, `notfqdn`, a non-public address) do not show up;
look at the log for those.

The list is sorted by hostname and holds at most 256 hostnames; when a new
one would exceed that, the one updated longest ago is dropped. A failed update
(`911`) keeps the shown addresses and last change time and only updates the
status and the update time. `GET` and `HEAD` work; other methods get `405`.
The page is self-contained: it loads nothing external, runs no script, and is
sent with `Cache-Control: no-store` and a Content-Security-Policy that forbids
scripts and framing.

### Behind an authenticating proxy

To log in to the status page through your reverse proxy instead (for example
with a passkey via Authelia, Authentik, Pocket ID with tinyauth, or
oauth2-proxy), set `STATUS_USER_HEADER` to the header in which the proxy
passes the logged-in user, e.g. `Remote-User`. A request to `/status` that
comes directly from an address in `TRUSTED_PROXIES` and carries a non-empty
value in that header is let in without the update credentials. Anything
else still gets the Basic Auth prompt, and the update endpoints always
require the update credentials. The Home Assistant add-on does not offer
this setting.

With Traefik, give `/status` its own route with a `forwardAuth` middleware
and list the header in `authResponseHeaders`, so Traefik replaces whatever a
client sends with the value from the auth server. This example uses
Authelia:

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: authelia
spec:
  forwardAuth:
    address: http://authelia.auth.svc.cluster.local:9091/api/authz/forward-auth
    authResponseHeaders:
      - Remote-User
---
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: homeddns
spec:
  entryPoints: [websecure]
  routes:
    # Routers: update endpoints with Basic Auth, no proxy login.
    - match: Host(`dyndns.example.com`)
      kind: Rule
      services:
        - name: homeddns
          port: 8053
    # Browsers: status page behind the proxy login.
    - match: Host(`dyndns.example.com`) && PathPrefix(`/status`)
      kind: Rule
      middlewares:
        - name: authelia
      services:
        - name: homeddns
          port: 8053
```

Then check that opening `/status` in a private window takes you to the
proxy's login page. Every address in `TRUSTED_PROXIES` can claim any user
on `/status`, so keep it to the proxy: if it is the whole pod network, any
pod in the cluster can reach the page. Narrow it or restrict access to
HomeDDNS with a NetworkPolicy.

## Responses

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

## Command line

```sh
homeddns                                  # same as "homeddns server"
homeddns server [--port N]                # run the DynDNS server
homeddns update <hostname> [--type A|AAAA] # set a record to this machine's public address
homeddns version                          # print the version
homeddns --list-providers                 # list the providers in this build
homeddns --help                           # show the commands and options
homeddns help update                      # show help for one command (also: update --help)
```

`update` looks up the machine's public IPv4 or IPv6 address at ipify.org,
uses `DOMAIN` as the zone and exits. Errors exit with status 1, command line
mistakes with status 2.

`homeddns server --port N` overrides `PORT`. `version`, `--list-providers`
and the help need no settings at all, and `update` needs `DOMAIN` and the
provider's settings but not `AUTH_USERNAME` and `AUTH_PASSWORD`. The lookup of
the public address has to finish within 30 seconds, rejects an answer that is
not a single address of the requested family, and changes no record when it
fails. `--type` accepts only `A` and `AAAA`.
