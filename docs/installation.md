# Installation

## Container image

`ghcr.io/treestack/homeddns` is available for linux/amd64, linux/arm64 and
linux/arm/v7. Tags: the version (e.g. `0.10.0`), the minor version (`0.10`) and
`latest`; pre-releases only get their full version. The image contains only
the static binary, runs as a non-root user (UID 65532) and starts the server
on port 8053. Arguments go to the binary, e.g.
`docker run --rm ghcr.io/treestack/homeddns version`.

The image declares a health check (`homeddns health`, every 30 seconds), so
`docker ps` shows the container as healthy once the server answers. The check
reads the port from `PORT`; if you change the port, set `PORT` rather than
passing `server --port`, or the check looks at the default port 8053.

With Docker Compose and an `.env` file for the secrets:

```yaml
# compose.yaml
services:
  homeddns:
    image: ghcr.io/treestack/homeddns:0.9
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

Add `https://github.com/treestack/homeddns` as an add-on repository in Home
Assistant, install **HomeDDNS**, fill in the Configuration tab and start it.
See [Home Assistant add-on](addon.md) for the options.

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

Settings and credentials come from a Secret generated from `secret.env`; to
mount the secrets as files instead, see [Secrets](secrets.md#kubernetes). The
`route53` overlay runs the pod with a ServiceAccount for
[IRSA](https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html):
set its `eks.amazonaws.com/role-arn` annotation to a role with the
[Route53 policy](providers.md#aws-route53), and leave the AWS keys out of
`secret.env`.

To use the manifests from your own kustomization, reference a release:

```yaml
resources:
  - https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.10.0
```

Expose the Service through your Ingress controller or a LoadBalancer. Behind
an Ingress, set `TRUSTED_PROXIES` to the controller's pod network (e.g.
`10.42.0.0/16`) and let the Ingress terminate TLS.

### NetworkPolicy

`TRUSTED_PROXIES` usually covers the whole pod network, so every pod in the
cluster could reach HomeDDNS as a "trusted proxy": it could set
`X-Forwarded-For` and, with `STATUS_USER_HEADER`, log in to the status page as
anyone. The optional component `network-policy` adds a NetworkPolicy that lets
only pods in the ingress controller's namespace reach HomeDDNS (`kube-system`
by default, where k3s runs Traefik). Outgoing traffic to the DNS provider stays
open.

```yaml
resources:
  - https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.10.0
components:
  - https://github.com/treestack/homeddns//deploy/kubernetes/components/network-policy?ref=v0.10.0
patches:
  # Only if your ingress controller runs elsewhere, e.g. ingress-nginx:
  - target: { kind: NetworkPolicy, name: homeddns }
    patch: |-
      - op: replace
        path: /spec/ingress/0/from/0/namespaceSelector/matchLabels/kubernetes.io~1metadata.name
        value: ingress-nginx
  # If Prometheus scrapes /metrics from inside the cluster, allow its namespace:
  - target: { kind: NetworkPolicy, name: homeddns }
    patch: |-
      - op: add
        path: /spec/ingress/0/from/-
        value:
          namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: monitoring
```

The policy only takes effect if the cluster's network plugin enforces
NetworkPolicies (k3s does by default; plain flannel does not). Probes from
the kubelet come from the node and are allowed by most plugins; if the pod
stops becoming ready after you add the component, allow the node network in
another `from` entry.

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
