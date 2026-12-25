<p align="center">
  <img src="docs/banner.jpg" alt="HomeDDNS – self-hosted dynamic DNS" width="100%">
</p>

<p align="center">
  <a href="https://github.com/treestack/homeddns/actions/workflows/ci.yml"><img src="https://github.com/treestack/homeddns/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/treestack/homeddns/releases/latest"><img src="https://img.shields.io/github/v/release/treestack/homeddns?sort=semver" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/treestack/homeddns" alt="License: MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/treestack/homeddns" alt="Go version"></a>
  <a href="#home-assistant-add-on"><img src="https://img.shields.io/badge/Home%20Assistant-add--on-41BDF5?logo=homeassistant&amp;logoColor=white" alt="Home Assistant add-on"></a>
</p>

# HomeDDNS

Self-hosted dynamic DNS for a domain you already own. Your router reports its
public address to HomeDDNS, and HomeDDNS updates the A/AAAA records directly
at your DNS provider, so `home.example.com` always points to your home
network. No third-party DynDNS account is needed.

Inspired by markussiebert's original HomeDDNS.

Supported DNS providers: **netcup** (CCP API), **AWS Route53** and **Cloudflare**.

```
router ──dyndns2 update──▶ HomeDDNS ──provider API──▶ DNS record
         (Basic Auth)                 (netcup / Route53 / Cloudflare)
```

HomeDDNS speaks the dyndns2 protocol that most routers and update clients
support (Fritz!Box, UniFi, OpenWrt, inadyn, ddclient). It runs as a container,
a Home Assistant add-on, on Kubernetes or as a single static binary.

**Contents:** [Quick start](#quick-start) ·
[Installation](#installation) · [Provider setup](#provider-setup) ·
[Reaching HomeDDNS](#reaching-homeddns) · [Router setup](#router-setup) ·
[Update API](#update-api) · [Settings](#settings) · [Security](#security) ·
[Troubleshooting](#troubleshooting) · [Development](#development)

## Quick start

1. Get API credentials from your DNS provider (see
   [Provider setup](#provider-setup)).
2. Start HomeDDNS, here with Docker and Route53:

   ```sh
   docker run -d --name homeddns --restart unless-stopped -p 8053:8053 \
     -e AUTH_USERNAME=dyndns -e AUTH_PASSWORD='a-long-random-password' \
     -e DOMAIN=example.com -e ALLOWED_HOSTNAMES=home.example.com \
     -e DNS_PROVIDER=aws_route53 \
     -e AWS_ACCESS_KEY_ID=AKIA… -e AWS_SECRET_ACCESS_KEY=… \
     ghcr.io/treestack/homeddns:latest
   ```

3. Send a test update with a public address:

   ```sh
   curl -u dyndns:a-long-random-password \
     "http://localhost:8053/nic/update?hostname=home.example.com&myip=198.51.100.7"
   ```

   The answer `good 198.51.100.7` means the record was written; the same
   request again answers `nochg 198.51.100.7`.
4. Check the record: `dig +short home.example.com`.
5. [Configure your router](#router-setup) to send updates from now on.

## Installation

### Container image

`ghcr.io/treestack/homeddns` is available for linux/amd64, linux/arm64 and
linux/arm/v7. Tags: the version (e.g. `0.5.0`), the minor version (`0.5`) and
`latest`; pre-releases only get their full version. The image contains only
the static binary, runs as a non-root user (UID 65532) and starts the server
on port 8053. Arguments go to the binary, e.g.
`docker run --rm ghcr.io/treestack/homeddns version`.

With Docker Compose and an `.env` file for the secrets:

```yaml
# compose.yaml
services:
  homeddns:
    image: ghcr.io/treestack/homeddns:0.4
    restart: unless-stopped
    ports:
      - "8053:8053"
    env_file: .env
    # for HTTPS, set SSL=true and mount the certificates (readable by UID 65532):
    # volumes:
    #   - ./ssl:/ssl:ro
```

```sh
# .env
AUTH_USERNAME=dyndns
AUTH_PASSWORD=a-long-random-password
DOMAIN=example.com
ALLOWED_HOSTNAMES=home.example.com
DNS_PROVIDER=netcup_ccp
NETCUP_CUSTOMER_NUMBER=12345
NETCUP_API_KEY=…
NETCUP_API_PASSWORD=…
```

### Home Assistant add-on

1. In Home Assistant, open Settings → Add-ons (called "Apps" in newer
   versions) → Add-on Store → ⋮ → Repositories and add
   `https://github.com/treestack/homeddns`.
2. Install **HomeDDNS**, fill in the Configuration tab and start it.

The add-on runs on amd64 and aarch64 systems and can serve HTTPS with
certificates from Home Assistant's `/ssl` folder, for example from the
Let's Encrypt add-on. Its Documentation tab explains every option; the
option names match the settings below in lower case (`auth_password` is
`AUTH_PASSWORD`).

### Kubernetes

Kustomize manifests are in [`deploy/kubernetes`](deploy/kubernetes): a base
with a hardened Deployment (non-root, read-only root filesystem, no
capabilities, probes on `/health`; passes the `restricted` Pod Security
Standard) and a ClusterIP Service on port 80, plus the example overlays
`netcup` and `route53`.

```sh
cd deploy/kubernetes/overlays/netcup
cp secret.env.example secret.env   # fill in; secret.env is ignored by Git
kubectl apply -n homeddns -k .
```

Settings and credentials come from a Secret generated from `secret.env`. The
`route53` overlay runs the pod with a ServiceAccount for
[IRSA](https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html):
set its `eks.amazonaws.com/role-arn` annotation to a role with the
[Route53 policy](#aws-route53), and leave the AWS keys out of `secret.env`.

To use the manifests from your own kustomization, reference a release:

```yaml
resources:
  - https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.5.0
```

Expose the Service through your Ingress controller or a LoadBalancer. Behind
an Ingress, set `TRUSTED_PROXIES` to the controller's pod network (e.g.
`10.42.0.0/16`) and let the Ingress terminate TLS.

### Binary

Every [release](https://github.com/treestack/homeddns/releases) has static
Linux binaries for amd64, arm64 and armv7
(`homeddns_<version>_linux_<arch>.tar.gz`). To run one as a service, put it at
`/usr/local/bin/homeddns`, the settings in `/etc/homeddns.env` (mode `0600`,
same format as the `.env` above) and add a systemd unit:

```ini
# /etc/systemd/system/homeddns.service
[Unit]
Description=HomeDDNS
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/homeddns server
EnvironmentFile=/etc/homeddns.env
DynamicUser=yes
Restart=on-failure
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload && sudo systemctl enable --now homeddns
journalctl -u homeddns -f
```

The binary can also update a record without a server: `homeddns update
home.example.com` looks up the machine's own public address and sets it
directly at the provider (see [Usage](#command-line)). Run it from cron on a
machine at home if your router cannot send dyndns2 updates.

## Provider setup

### netcup

Your domain's DNS zone must be managed in the netcup CCP.

1. In the [CCP](https://www.customercontrolpanel.de/), open Stammdaten → API.
2. Create an API key and an API password. The customer number is shown at
   the top of the CCP.
3. Set `DNS_PROVIDER=netcup_ccp` (the default) and:

| Setting | Description |
|---|---|
| `NETCUP_CUSTOMER_NUMBER` | customer number |
| `NETCUP_API_KEY` | API key |
| `NETCUP_API_PASSWORD` | API password |

Missing values are read from `~/.homeddns/netcup_credentials`:

```ini
customer_number = 12345
api_key = ...
api_password = ...
```

netcup sets TTLs per zone, so `DNS_TTL` has no effect with this provider.

### AWS Route53

Your domain needs a public hosted zone in Route53.

1. In IAM, create a user (e.g. `homeddns`) without console access.
2. Attach an inline policy that allows changing only your zone (replace
   the zone ID, shown in the Route53 console):

   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Action": ["route53:ListResourceRecordSets", "route53:ChangeResourceRecordSets"],
         "Resource": "arn:aws:route53:::hostedzone/Z0123456789ABC"
       }
     ]
   }
   ```

3. Under Security credentials, create an access key.
4. Set `DNS_PROVIDER=aws_route53` (or `route53`) and:

| Setting | Description |
|---|---|
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | the access key (both needed) |
| `ROUTE53_ZONE_ID` | the hosted zone ID (`/hostedzone/` prefix allowed); recommended |
| `AWS_SESSION_TOKEN` | only for temporary credentials |
| `AWS_REGION` | not needed: Route53 is global, default `us-east-1` |

Without `ROUTE53_ZONE_ID`, HomeDDNS finds the zone itself: the public hosted
zone with the longest matching name, so a delegated `dyn.example.com` zone
wins over `example.com`. This needs one more permission:

```json
{ "Effect": "Allow", "Action": "route53:ListHostedZones", "Resource": "*" }
```

The condition key `route53:ChangeResourceRecordSetsNormalizedRecordNames`
can restrict the policy to certain names. Without static keys, credentials
come from the standard AWS chain (`~/.aws`, IRSA/web identity, instance or
container roles); on EKS, use IRSA and no keys are needed.

Records get `DNS_TTL`. An update replaces a multi-value record set with the
single new address. Private zones are ignored; alias and routing-policy
records are never changed.

### Cloudflare

Your domain needs to be a zone in your Cloudflare account.

1. Under My Profile → API Tokens, create a token from the template **Edit
   zone DNS**, limited to your zone (permission Zone → DNS → Edit).
2. Copy the zone ID from the zone's Overview page (recommended), or add the
   permission Zone → Zone → Read so HomeDDNS can find the zone by name.
3. Set `DNS_PROVIDER=cloudflare` and:

| Setting | Description |
|---|---|
| `CLOUDFLARE_API_TOKEN` | the API token |
| `CLOUDFLARE_ZONE_ID` | the zone ID; recommended |

Without `CLOUDFLARE_ZONE_ID`, the zone of a hostname is the active zone named
like the hostname or its longest parent domain.

Records get `DNS_TTL`, which Cloudflare accepts from 60 to 86400 seconds
(30 on Enterprise). An update replaces all records of the name and type with
one record. A record that is proxied (orange cloud) stays proxied with an
automatic TTL, and its comment and tags are kept; new records are created as
DNS only. HomeDDNS has not been tested against the real Cloudflare API by its
maintainers yet; reports are welcome.

## Reaching HomeDDNS

The router must be able to reach HomeDDNS. There are two ways:

**In your home network** (e.g. the Home Assistant add-on, or a container on
a home server): the router calls HomeDDNS at its LAN address, and nothing
needs to be exposed to the internet. HomeDDNS then sees the router's
*private* address, which it rejects, so the router **must send its public
address** in `myip`/`myipv6` (every router setup below does).

**On the internet** (a VPS or a cluster): put HomeDDNS behind a reverse
proxy with HTTPS, or forward a port and turn on HTTPS in HomeDDNS itself
(`SSL=true`, `CERTFILE`, `KEYFILE`). Without `myip`, HomeDDNS uses the
address the router connects from. Behind a proxy, set `TRUSTED_PROXIES` to
the proxy's address so the client address is taken from `X-Forwarded-For`.
Plain HTTP over the internet sends the password readable to everyone on the
way; always use HTTPS there.

**IPv6 and DS-Lite / CGNAT:** if your connection has no public IPv4
address, update only the AAAA record. Send `myipv6` and leave `myip` empty
or away; empty values are ignored. CGNAT addresses (`100.64.0.0/10`) are
rejected like private ones. With `CLEANUP_STALE_RECORD=true`, an update of
only one address family deletes the record of the other one, so an old A
record does not keep pointing to an address you no longer have.

## Router setup

In the examples, `dyndns.example.com:8053` is where your router reaches
HomeDDNS (use `http://` and the LAN address for HomeDDNS in your home
network), `home.example.com` the name to update, and `dyndns` /
`a-long-random-password` the credentials.

### Fritz!Box

Internet → Permit Access → DynDNS, DynDNS provider "User-defined":

- **Update URL:**
  `https://dyndns.example.com:8053/nic/update?hostname=<domain>&myip=<ipaddr>&myipv6=<ip6addr>`
- **Domain name:** `home.example.com`
- **Username / Password:** your credentials

Type the placeholders `<domain>`, `<ipaddr>` and `<ip6addr>` literally; the
Fritz!Box fills them in.

### UniFi

Settings → Internet → your WAN → Dynamic DNS → Create New:

- **Service:** `custom`
- **Hostname:** `home.example.com`
- **Username / Password:** your credentials
- **Server:** `dyndns.example.com:8053/nic/update?hostname=%h&myip=%i`

### OpenWrt

With the `ddns-scripts` package (LuCI: Services → Dynamic DNS), use a custom
update URL:

```
https://[USERNAME]:[PASSWORD]@dyndns.example.com:8053/nic/update?hostname=[DOMAIN]&myip=[IP]
```

with lookup hostname and domain `home.example.com`. Create a second entry
with IPv6 enabled for the AAAA record.

### inadyn

```
custom homeddns {
    username    = dyndns
    password    = a-long-random-password
    ddns-server = dyndns.example.com:8053
    ddns-path   = "/nic/update?hostname=%h&myip=%i"
    hostname    = home.example.com
}
```

### ddclient

```
protocol=dyndns2
use=web
ssl=yes
server=dyndns.example.com:8053
login=dyndns
password='a-long-random-password'
home.example.com
```

### Anything else

Any client that can call a URL with Basic Auth works, see
[Update API](#update-api). A cron job on a home machine:

```sh
*/5 * * * * curl -fsS -u dyndns:a-long-random-password "https://dyndns.example.com:8053/nic/update?hostname=home.example.com" >/dev/null
```

## Update API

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
  addresses are rejected unless `ALLOW_PRIVATE_IPS=true`.
- Wildcards work: `hostname=*.example.com` (or `/%2A.example.com`).
- `GET /health` answers `OK` without authentication.

### Status page

Open `https://dyndns.example.com/status` in a browser and log in with the
update credentials. It lists every hostname updated since the server
started: its current addresses, whether the last update changed the
records, was already up to date or failed, and when the hostname was last
updated and last changed. The page refreshes every minute.

The history is kept in memory only: after a restart the page is empty until
each router sends its next update. Requests rejected before reaching the
DNS provider (`nohost`, `notfqdn`, a non-public address) do not show up;
look at the log for those.

#### Behind an authenticating proxy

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

### Command line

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

## Settings

Settings come from environment variables. When `ADDON_OPTIONS_PATH` points
to a Home Assistant `options.json`, its non-empty values take precedence
(`auth_password` there is `AUTH_PASSWORD` here). Provider settings are
listed under [Provider setup](#provider-setup).

| Setting | Default | Description |
|---|---|---|
| `AUTH_USERNAME` | required for `server` | Basic Auth username |
| `AUTH_PASSWORD` | required for `server` | Basic Auth password (plain text) |
| `DNS_PROVIDER` | `netcup_ccp` | `netcup_ccp`, `aws_route53` (alias `route53`) or `cloudflare` |
| `DOMAIN` | — | zone for hostnames within it; otherwise the zone comes from the Public Suffix List. Required for `update` |
| `ALLOWED_HOSTNAMES` | all | comma-separated hostnames; `*.suffix` allows every name below `suffix` |
| `DNS_TTL` | `60` | record TTL in seconds (positive) |
| `TRUSTED_PROXIES` | — | comma-separated CIDRs/addresses whose `X-Forwarded-For` is trusted |
| `STATUS_USER_HEADER` | — | header from a trusted proxy that logs in to the status page, e.g. `Remote-User`; see [Behind an authenticating proxy](#behind-an-authenticating-proxy). Not available in the add-on |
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

### Logs

Logs go to standard output. In a terminal, the default format provides a
compact timestamp, colored severity and message with structured fields.
Set `NO_COLOR=1` to disable ANSI colors. Redirected and container logs use
key-value text by default, preserving the previous format. Set
`LOG_FORMAT=json` for newline-delimited structured logs (e.g. for Docker
or Kubernetes collectors), or `LOG_FORMAT=pretty` to select the compact
format explicitly. The Home Assistant configuration also offers a log format
option. `LOG_LEVEL=debug` includes additional diagnostics.

## Security

- **Always set `ALLOWED_HOSTNAMES`.** Without it, anyone with the password
  can point any name in your zones anywhere.
- **Use a long random password** and HTTPS whenever updates cross the
  internet. After 10 failed logins within 15 minutes, a client is blocked
  for 15 minutes.
- **Give the provider credentials as little as possible:** for Route53, the
  policy above limited to your zone; for Cloudflare, a token limited to DNS
  edits in your zone; for netcup, the API key can be
  deleted in the CCP at any time.
- Secrets are never written to the log.

Found a vulnerability? Please report it privately, see [SECURITY.md](SECURITY.md).

### Verifying a release

The release checksums and both images are signed keylessly with
[cosign](https://github.com/sigstore/cosign) by the release workflow:

```sh
ID='^https://github\.com/treestack/homeddns/\.github/workflows/release\.yml@refs/tags/v'
ISSUER=https://token.actions.githubusercontent.com

sha256sum --check --ignore-missing checksums.txt
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"

cosign verify ghcr.io/treestack/homeddns:0.5.0 \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"
cosign verify ghcr.io/treestack/homeddns-addon:0.5.0 \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"
```

Each release archive also has an SPDX SBOM.

## Troubleshooting

Look at the log first (`docker logs homeddns`, the add-on's Log tab,
`journalctl -u homeddns`); `LOG_LEVEL=debug` shows more.

| Symptom | Cause and fix |
|---|---|
| `401` | Username or password wrong. Check for spaces or quotes copied into the router. |
| `429` | Too many failed logins from this address; wait 15 minutes after fixing the password. |
| `nohost` | The hostname is not in `ALLOWED_HOSTNAMES`; add it or a `*.` pattern. |
| `notfqdn` | The hostname is missing, or the router did not replace its placeholder (check the update URL). |
| `911`, log says the address is not public | HomeDDNS got a private or CGNAT address: the router reaches it inside the LAN without sending `myip`, or the connection has no public IPv4 (see [Reaching HomeDDNS](#reaching-homeddns)). |
| `911`, log shows a provider error | Wrong credentials, or the zone is not found: check `DOMAIN`, the Route53 zone ID or IAM policy (`AccessDenied` names the missing action), the Cloudflare token's permissions and zone ID, or that the zone is managed at netcup. |
| A hostname is missing on `/status` | No update reached the DNS provider for it since the last restart, or it was rejected (see the log). |
| Router reports success, but DNS shows the old address | Resolvers cache the old record until its TTL runs out; ask the provider's name server directly: `dig home.example.com @<name server>`. |
| The server does not start | The log names the missing setting, e.g. `AUTH_PASSWORD` or the provider credentials. |

## Development

All tasks run through [mise](https://mise.jdx.dev/), which also installs the
pinned Go version:

```sh
mise install        # install the toolchain
mise run test       # run all tests
mise run test:race  # tests with the race detector
mise run fmt:check  # fail on unformatted files
mise run vuln       # govulncheck
mise run lint:actions    # lint the workflows and their shell scripts (arbitre, shellcheck)
mise run lint:k8s        # render and validate the Kubernetes overlays
mise run release:check   # check the GoReleaser configuration
mise run release:snapshot
                    # build archives and local images in dist/ without publishing
ROUTE53_TEST_HOSTNAME=ddns-test.example.com mise run test:route53
                    # live check against your Route53 zone (unused hostname; cleans up)
CLOUDFLARE_TEST_HOSTNAME=ddns-test.example.com mise run test:cloudflare
                    # the same against your Cloudflare zone (needs CLOUDFLARE_API_TOKEN)
mise run build      # build bin/homeddns (static, version "dev")
mise run run        # run the server with settings from the environment
```

Set `VERSION` to stamp a version into the binary (`VERSION=1.0.0 mise run build`).

Changes reach `main` only through pull requests that pass CI. CI runs these
checks for every push to `main`, every pull request and once a week, so newly
published vulnerabilities show up. Dependabot opens weekly
pull requests for GitHub Actions, base images and Go modules. Go and the tools
in `mise.toml` are updated by hand; a failing vulnerability scan in the weekly
run is the reminder for Go.

### Releasing

1. Set the new version in `deploy/kubernetes/base/kustomization.yaml`
   (`newTag`) and `homeddns/config.yaml` (`version`) in a pull request and
   merge it once CI passes. The release workflow fails if either does not
   match the tag (`TAG=v1.2.3 mise run release:versions` checks it locally).
2. Tag and push: `git tag -a v1.2.3 -m v1.2.3 && git push origin v1.2.3`. A
   suffix such as `v1.2.3-rc.1` makes a pre-release.
3. The release workflow runs the checks again, then GoReleaser publishes the
   GitHub release with the changelog, the archives, SBOMs, checksums and
   signatures, and pushes and signs both images.
4. When a release adds a new image, check that its ghcr.io package is
   public, and make it public in the organisation's package settings if not.

### Adding a provider

1. Create `internal/provider/<name>/` implementing `provider.Provider` and
   calling `provider.Register("<name>", factory)` from `init`. Read settings
   only through the `provider.Settings` passed to the factory.
2. Run `providertest.RunContract` against it in its tests.
3. Add a blank import of the package to `main.go`.

## License

MIT, see [LICENSE](LICENSE).
