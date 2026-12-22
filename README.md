# HomeDDNS

Self-hosted DynDNS server for your home network. Routers and other dyndns2
clients (inadyn, UniFi, Fritz!Box) update A/AAAA records of a domain you
already own, through that domain's DNS provider.

Inspired by markussiebert's original HomeDDNS.

Supported DNS providers: `netcup_ccp` (netcup CCP API) and `aws_route53` (AWS Route53).

## Installation

### Container image

```sh
docker run -d --name homeddns -p 8053:8053 \
  -e AUTH_USERNAME=dyndns -e AUTH_PASSWORD=change-me \
  -e DOMAIN=example.com -e ALLOWED_HOSTNAMES=home.example.com \
  -e DNS_PROVIDER=aws_route53 -e AWS_ACCESS_KEY_ID=… -e AWS_SECRET_ACCESS_KEY=… \
  ghcr.io/treestack/homeddns:latest
```

The image `ghcr.io/treestack/homeddns` is available for linux/amd64,
linux/arm64 and linux/arm/v7, tagged with the version (`0.1.0`), the minor
version (`0.1`) and `latest`; pre-releases only get their full version. It
contains only the static binary, runs as a non-root user (UID 65532) and starts
the server on port 8053. Arguments are passed to the binary, for example
`docker run --rm ghcr.io/treestack/homeddns version`. For TLS, mount your
certificates at `/ssl/`.

### Home Assistant add-on

Add `https://github.com/treestack/homeddns` as a repository in Home
Assistant's add-on store (called "apps" in newer versions; ⋮ → Repositories),
install **HomeDDNS** and configure it on its Configuration tab; the Documentation tab explains every option. The add-on runs on amd64
and aarch64 systems, uses the image `ghcr.io/treestack/homeddns-addon`
(available from v0.2.0) and can serve HTTPS with certificates from Home
Assistant's `/ssl` folder.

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
set its `eks.amazonaws.com/role-arn` annotation to a role with the Route53
permissions below, and leave the AWS keys out of `secret.env`.

To use the manifests from your own kustomization, reference a release
(v0.2.0 or later):

```yaml
resources:
  - https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.2.0
```

To reach the server from routers, expose the Service through your Ingress
controller or a LoadBalancer. Behind an Ingress, set `TRUSTED_PROXIES` to the
controller's pod network (e.g. `10.42.0.0/16`) so the client address is taken
from `X-Forwarded-For`, and let the Ingress terminate TLS.

### Binaries

Every [release](https://github.com/treestack/homeddns/releases) has static
Linux binaries for amd64, arm64 and armv7 (`homeddns_<version>_linux_<arch>.tar.gz`),
an SPDX SBOM per archive and a `checksums.txt`.

### Verifying a release

```sh
sha256sum --check --ignore-missing checksums.txt

cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/treestack/homeddns/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

cosign verify ghcr.io/treestack/homeddns:0.1.0 \
  --certificate-identity-regexp '^https://github\.com/treestack/homeddns/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The checksum file and the image are signed keylessly with
[cosign](https://github.com/sigstore/cosign) by the release workflow.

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
mise run test:race  # tests with the race detector
mise run fmt:check  # fail on unformatted files
mise run vuln       # govulncheck
mise run lint:actions    # lint the GitHub Actions workflows
mise run lint:k8s        # render and validate the Kubernetes overlays
mise run release:check   # check the GoReleaser configuration
mise run release:snapshot
                    # build archives and local images in dist/ without publishing
ROUTE53_TEST_HOSTNAME=ddns-test.example.com mise run test:route53
                    # live check against your Route53 zone (unused hostname; cleans up)
mise run build      # build bin/homeddns (static, version "dev")
mise run run        # run the server with settings from the environment
```

Set `VERSION` to stamp a version into the binary (`VERSION=1.0.0 mise run build`).

CI runs these checks for every push to `main` and every pull request.

### Releasing

1. Set the new version in `deploy/kubernetes/base/kustomization.yaml`
   (`newTag`) and `homeddns/config.yaml` (`version`), commit, push and make
   sure CI passes on `main`. The release workflow fails if either does not
   match the tag (`TAG=v0.2.0 mise run release:versions` checks it locally).
2. Tag and push: `git tag v0.1.0 && git push origin v0.1.0`. A suffix such as
   `v0.2.0-rc.1` makes a pre-release.
3. The release workflow runs the checks again, then GoReleaser publishes the
   GitHub release with the changelog, the archives, SBOMs, checksums and
   signatures, and pushes and signs both images.
4. After the first release of a new image (`homeddns-addon` from v0.2.0),
   check that its ghcr.io package is public, and make it public in the
   organisation's package settings on GitHub if not.

### Adding a provider

1. Create `internal/provider/<name>/` implementing `provider.Provider` and
   calling `provider.Register("<name>", factory)` from `init`. Read settings
   only through the `provider.Settings` passed to the factory.
2. Run `providertest.RunContract` against it in its tests.
3. Add a blank import of the package to `main.go`.

## License

MIT, see [LICENSE](LICENSE).
