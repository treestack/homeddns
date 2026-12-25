# Installation

## Container image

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
    image: ghcr.io/treestack/homeddns:0.5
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

## Home Assistant add-on

1. In Home Assistant, open Settings → Add-ons (called "Apps" in newer
   versions) → Add-on Store → ⋮ → Repositories and add
   `https://github.com/treestack/homeddns`.
2. Install **HomeDDNS**, fill in the Configuration tab and start it.

The add-on runs on amd64 and aarch64 systems and can serve HTTPS with
certificates from Home Assistant's `/ssl` folder, for example from the
Let's Encrypt add-on. Its Documentation tab explains every option; the
option names match the [settings](settings.md) in lower case
(`auth_password` is `AUTH_PASSWORD`).

## Kubernetes

Kustomize manifests are in
[`deploy/kubernetes`](https://github.com/treestack/homeddns/tree/main/deploy/kubernetes):
a base with a hardened Deployment (non-root, read-only root filesystem, no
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
[Route53 policy](providers.md#aws-route53), and leave the AWS keys out of
`secret.env`.

To use the manifests from your own kustomization, reference a release:

```yaml
resources:
  - https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.5.0
```

Expose the Service through your Ingress controller or a LoadBalancer. Behind
an Ingress, set `TRUSTED_PROXIES` to the controller's pod network (e.g.
`10.42.0.0/16`) and let the Ingress terminate TLS.

## Binary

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
directly at the provider (see [Command line](api.md#command-line)). Run it
from cron on a machine at home if your router cannot send dyndns2 updates.
