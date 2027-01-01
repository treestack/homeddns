# Update API

```sh
# dyndns2 style
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10"
# dual stack
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10"
```

- `myip` takes an IPv4 or IPv6 address, `myipv6` an IPv6 address. Without
  either, the address the client connects from is used (IPv4 sets A, IPv6
  sets AAAA).
- Private, CGNAT, link-local, loopback, multicast and documentation
  addresses are rejected unless `ALLOW_PRIVATE_IPS=true`; see
  [How it works](how-it-works.md#addresses) for the rules.
- Each of `hostname`, `myip` and `myipv6` may appear only once, and all
  parameters must be URL-encoded; otherwise the answer is `911` and no
  record changes. An empty value such as `myip=` counts as absent.
- Wildcards work: `hostname=*.example.com`, if `ALLOWED_HOSTNAMES` allows them.
- Only `GET` is accepted on the update endpoints; other methods get `405`.
- `/nic/update/` with a trailing slash works like `/nic/update`, for routers that send it.
- `GET /health` answers `OK` for any method, without authentication and without calling the DNS provider.

## Status page

Open `https://dyndns.example.com/status` in a browser (the bare
`https://dyndns.example.com/` redirects there) and log in with the update
credentials. It lists every hostname updated since the server
started: its current addresses (the latest one per address family, also
when the router updates IPv4 and IPv6 in separate requests), whether the
last update changed the records, was already up to date or failed, and when
the hostname was last updated and last changed. The page refreshes every
minute; its footer shows the running HomeDDNS version.

![Status page with three hostnames: one failed update, one up to date, one updated](status.png)

The history is kept in memory only: after a restart the page is empty until
each router sends its next update. `nohost` and `notfqdn` do not show up;
look at the log for those.

The list is sorted by hostname and holds at most 256 hostnames; when a new
one would exceed that, the one updated longest ago is dropped. `GET` and
`HEAD` work; other methods get `405`.

### Why an update failed

A `911` shows up under the hostname with its reason, in red while the last
update failed and as a small "last failure" line once a later update
succeeded. The reason is one of a fixed list (see
[Troubleshooting](troubleshooting.md)); the provider's own error message stays
in the log. A `911` for an unusable address (private, CGNAT, invalid) is shown
too, once the hostname passed `ALLOWED_HOSTNAMES`.

For a dual-stack update the page says what happened to each record, for
example "IPv4 updated to 198.51.0.20; IPv6 2a01:4f8::2 failed. The DNS
provider did not answer in time." A record changed before the other one
failed shows its new address and counts as a change for "changed … ago";
every other record keeps the address shown before. The router's response
does not change: `911` with the addresses on `/nic/update` for provider
failures, a bare `911` otherwise.
The page is self-contained: it loads nothing external, runs no script, and is
sent with `Cache-Control: no-store` and a Content-Security-Policy that forbids
scripts and framing.

Scripts and monitoring tools (Uptime Kuma, a Home Assistant `rest` sensor)
can ask for the same data as JSON with `Accept: application/json`; browsers
always get the page:

```sh
curl -u dyndns:secret -H 'Accept: application/json' https://dyndns.example.com/status
```

```json
{
  "version": "0.10.0",
  "started": "2026-12-26T11:00:00Z",
  "hostnames": [
    {
      "hostname": "home.example.com",
      "status": "good",
      "addresses": ["198.51.0.10", "2a01:4f8:1:2::10"],
      "last_update": "2026-12-26T12:00:00Z",
      "last_change": "2026-12-26T12:00:00Z",
      "last_failure": {
        "time": "2026-12-26T11:45:00Z",
        "reason": "timeout",
        "message": "The DNS provider did not answer in time.",
        "records": [
          { "type": "A", "address": "198.51.0.10", "result": "changed" },
          { "type": "AAAA", "address": "2a01:4f8:1:2::10", "result": "failed" }
        ]
      }
    }
  ]
}
```

`status` is the word of the last update (`good`, `nochg` or `911`), times are
UTC, and `last_change` is `null` until a change was seen since the server
started. `last_failure` is `null` until a `911` was recorded and then stays
until the server restarts; `records` lists each record's `result`
(`changed`, `unchanged`, `failed`, `not attempted`) and is empty when the
address was rejected before the provider.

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
client sends with the value from the auth server. On the route for the
routers, remove the header with a `headers` middleware: then a value a client
sends never reaches HomeDDNS, even on a request that the `/status` route
does not match. (HomeDDNS itself accepts the header only on a request whose
path is literally `/status`, not a percent-encoded spelling such as
`/%73tatus`.) This example uses Authelia:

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
# An empty value removes the header from the request.
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: strip-remote-user
spec:
  headers:
    customRequestHeaders:
      Remote-User: ""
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
      middlewares:
        - name: strip-remote-user
      services:
        - name: homeddns
          port: 80
    # Browsers: status page behind the proxy login.
    - match: Host(`dyndns.example.com`) && PathPrefix(`/status`)
      kind: Rule
      middlewares:
        - name: authelia
      services:
        - name: homeddns
          port: 80
```

Keycloak cannot answer `forwardAuth` itself; put
[oauth2-proxy](https://oauth2-proxy.github.io/oauth2-proxy/) in between. In
Keycloak, create a confidential client `homeddns` with the redirect URI
`https://dyndns.example.com/oauth2/callback` and a client role `dashboard`,
and give that role to everyone who may see the page. oauth2-proxy answers
`202` with `X-Auth-Request-User` for a logged-in user and sends everyone else
to Keycloak:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: oauth2-proxy
spec:
  replicas: 1
  selector:
    matchLabels: { app: oauth2-proxy }
  template:
    metadata:
      labels: { app: oauth2-proxy }
    spec:
      containers:
        - name: oauth2-proxy
          image: quay.io/oauth2-proxy/oauth2-proxy:v7.15.6
          ports:
            - { name: http, containerPort: 4180 }
          env:
            - { name: OAUTH2_PROXY_PROVIDER, value: keycloak-oidc }
            - { name: OAUTH2_PROXY_OIDC_ISSUER_URL, value: "https://keycloak.example.com/realms/example" }
            - { name: OAUTH2_PROXY_CLIENT_ID, value: homeddns }
            # client-secret: from Keycloak; cookie-secret: openssl rand -base64 32 | head -c 32
            - name: OAUTH2_PROXY_CLIENT_SECRET
              valueFrom: { secretKeyRef: { name: oauth2-proxy, key: client-secret } }
            - name: OAUTH2_PROXY_COOKIE_SECRET
              valueFrom: { secretKeyRef: { name: oauth2-proxy, key: cookie-secret } }
            - { name: OAUTH2_PROXY_CODE_CHALLENGE_METHOD, value: S256 }
            # Access is decided by the client role, not the email address.
            - { name: OAUTH2_PROXY_EMAIL_DOMAINS, value: "*" }
            - { name: OAUTH2_PROXY_ALLOWED_ROLES, value: "homeddns:dashboard" }
            - { name: OAUTH2_PROXY_HTTP_ADDRESS, value: "0.0.0.0:4180" }
            # forwardAuth mode: 202 when logged in, otherwise a redirect to Keycloak.
            # The callback URL is built from X-Forwarded-Host, so several host
            # names work without a fixed redirect URL.
            - { name: OAUTH2_PROXY_UPSTREAMS, value: "static://202" }
            - { name: OAUTH2_PROXY_REVERSE_PROXY, value: "true" }
            - { name: OAUTH2_PROXY_SET_XAUTHREQUEST, value: "true" }
            - { name: OAUTH2_PROXY_SKIP_PROVIDER_BUTTON, value: "true" }
---
apiVersion: v1
kind: Service
metadata:
  name: oauth2-proxy
spec:
  selector: { app: oauth2-proxy }
  ports:
    - { name: http, port: 80, targetPort: http }
---
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: oauth2-proxy
spec:
  forwardAuth:
    address: http://oauth2-proxy.homeddns.svc.cluster.local/
    authResponseHeaders:
      - X-Auth-Request-User
---
# For the router Ingress: an empty value removes the header from the request.
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: strip-auth-request-user
spec:
  headers:
    customRequestHeaders:
      X-Auth-Request-User: ""
---
# /status behind the login; more specific than the "/" route of the routers.
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: homeddns-dashboard
  annotations:
    traefik.ingress.kubernetes.io/router.middlewares: homeddns-oauth2-proxy@kubernetescrd
spec:
  ingressClassName: traefik
  rules:
    - host: dyndns.example.com
      http:
        paths:
          - path: /status
            pathType: Prefix
            backend: { service: { name: homeddns, port: { number: 80 } } }
---
# Keycloak redirects back to /oauth2/callback.
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: oauth2-proxy
spec:
  ingressClassName: traefik
  rules:
    - host: dyndns.example.com
      http:
        paths:
          - path: /oauth2
            pathType: Prefix
            backend: { service: { name: oauth2-proxy, port: { number: 80 } } }
```

This assumes everything runs in the namespace `homeddns` (the middleware
annotation is `<namespace>-<name>@kubernetescrd`) and HomeDDNS has

```sh
STATUS_USER_HEADER=X-Auth-Request-User
TRUSTED_PROXIES=10.42.0.0/16   # the pod network Traefik runs in, k3s default
```

Add TLS to both Ingresses as for the router Ingress, and add
`homeddns-strip-auth-request-user@kubernetescrd` to the
`traefik.ingress.kubernetes.io/router.middlewares` annotation of the router
Ingress, so a client cannot send its own `X-Auth-Request-User` to HomeDDNS.

Then check that opening `/status` in a private window takes you to the
proxy's login page. Every address in `TRUSTED_PROXIES` can claim any user
on `/status`, so keep it to the proxy: if it is the whole pod network, any
pod in the cluster can reach the page. Narrow it or restrict access to
HomeDDNS with the [NetworkPolicy component](installation.md#networkpolicy).

## Metrics

`GET /metrics` answers the [Prometheus text
format](https://prometheus.io/docs/instrumenting/exposition_formats/) and needs
the update credentials (Basic Auth; the proxy login of the status page does
not apply). The counters start at zero when the server starts.

| Metric | Type | Meaning |
|---|---|---|
| `homeddns_last_update_timestamp_seconds{hostname}` | gauge | last update request of the hostname, Unix time |
| `homeddns_last_update_success{hostname}` | gauge | `1` after `good` or `nochg`, `0` after `911` |
| `homeddns_last_change_timestamp_seconds{hostname}` | gauge | last record change; absent until one was seen |
| `homeddns_updates_total{result}` | counter | update responses by word: `good`, `nochg`, `notfqdn`, `nohost`, `911` |
| `homeddns_failed_logins_total` | counter | failed logins |
| `homeddns_blocked_requests_total` | counter | requests answered with `429` |
| `homeddns_build_info{version}` | gauge | always `1`; the version as `homeddns version` prints it |
| `homeddns_start_time_seconds` | gauge | server start, Unix time |

The per-hostname series cover the hostnames on the status page, so they
start empty after a restart and appear with each router's next update.

A scrape configuration and an alert for a router that has gone quiet or
whose last update failed:

```yaml
# prometheus.yml
scrape_configs:
  - job_name: homeddns
    scheme: https
    basic_auth:
      username: dyndns
      password_file: /etc/prometheus/homeddns-password
    static_configs:
      - targets: [dyndns.example.com]
---
# rules.yml
groups:
  - name: homeddns
    rules:
      - alert: DynDNSRouterSilent
        expr: time() - homeddns_last_update_timestamp_seconds > 6 * 3600
        for: 15m
        annotations:
          summary: "{{ $labels.hostname }} has not sent an update for 6 hours"
      - alert: DynDNSUpdateFailing
        expr: homeddns_last_update_success == 0
        for: 30m
        annotations:
          summary: "The last update of {{ $labels.hostname }} failed"
```

Failed scrapes count as failed logins, so a wrong password in the scrape
configuration blocks Prometheus's address like any other client. With the
[NetworkPolicy component](installation.md#networkpolicy), also allow the
namespace Prometheus runs in.

## Responses

| Response | HTTP | Meaning |
|---|---|---|
| `good <addresses>` | 200 | at least one record changed |
| `nochg <addresses>` | 200 | records already had these addresses |
| `notfqdn` | 200 | hostname missing or invalid |
| `nohost` | 403 | hostname not in `ALLOWED_HOSTNAMES` |
| `911` | 200 | malformed or repeated parameters, invalid or non-public address, or DNS provider error (then with addresses); `/status` shows the reason |
| — | 401 | missing or wrong credentials |
| — | 429 | 10 failed logins from this client (IPv6: its /64) within 15 minutes; `Retry-After: 900` |
| — | 405 | method other than GET |
| — | 404 | any other path; the hostname goes in the `hostname` parameter |

If a dual-stack update changes one record and fails on the other, the
answer is `911` so the client retries; the log names both records and the
status page shows [why the update failed](#why-an-update-failed).

## Command line

```sh
homeddns                                  # same as "homeddns server"
homeddns server [--port N]                # run the DynDNS server
homeddns update <hostname> [--type A|AAAA] # set a record to this machine's public address
homeddns version                          # print the version
homeddns health [--port N]                # check that the local server answers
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

`health` requests `/health` from the server on the same host, at `--port`,
`PORT` or 8053, over HTTPS when `SSL=true`, and exits with status 0 if it
answers 200 within 5 seconds, otherwise 1 with the reason on stderr. It reads
no other settings, so it needs neither credentials nor provider settings, and
it accepts the server's certificate even though it is issued for the public
name. The container image uses it as its health check.
