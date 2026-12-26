# Secrets

Passwords and API keys can be given as environment variables, which is the
simplest way, or as files. Files keep secrets out of `docker inspect`,
`/proc/<pid>/environ` and crash dumps, and they are what Docker secrets,
Kubernetes Secret volumes and secret managers such as
[OpenBao](https://openbao.org/) and [HashiCorp Vault](https://www.vaultproject.io/)
(through their agent) deliver.

## `*_FILE` settings

These settings can also be given as `<NAME>_FILE`, the path of a file that
holds the value:

| Setting | File variant |
|---|---|
| `AUTH_USERNAME` | `AUTH_USERNAME_FILE` |
| `AUTH_PASSWORD` | `AUTH_PASSWORD_FILE` |
| `NETCUP_CUSTOMER_NUMBER` | `NETCUP_CUSTOMER_NUMBER_FILE` |
| `NETCUP_API_KEY` | `NETCUP_API_KEY_FILE` |
| `NETCUP_API_PASSWORD` | `NETCUP_API_PASSWORD_FILE` |
| `AWS_ACCESS_KEY_ID` | `AWS_ACCESS_KEY_ID_FILE` |
| `AWS_SECRET_ACCESS_KEY` | `AWS_SECRET_ACCESS_KEY_FILE` |
| `AWS_SESSION_TOKEN` | `AWS_SESSION_TOKEN_FILE` |
| `CLOUDFLARE_API_TOKEN` | `CLOUDFLARE_API_TOKEN_FILE` |

No other setting has a file variant.

- The value is the file content without trailing line breaks. Spaces and
  other characters are kept as they are, so a file written with `echo` or by
  a template that ends in a newline works.
- Give a secret either directly or as a file, not both: HomeDDNS refuses to
  start and names both settings. An empty `<NAME>_FILE` counts as not set.
- A missing, unreadable or empty file stops the server at startup with an
  error that names the setting and the path. The content is never written to
  the log or to an error message.
- Make the files readable only by the user HomeDDNS runs as (in the container
  image, UID 65532), for example mode `0400`. HomeDDNS does not check the
  mode.

## Docker

With Docker Compose secrets:

```yaml
services:
  homeddns:
    image: ghcr.io/treestack/homeddns:0.6
    environment:
      AUTH_USERNAME: dyndns
      AUTH_PASSWORD_FILE: /run/secrets/homeddns_password
      CLOUDFLARE_API_TOKEN_FILE: /run/secrets/cloudflare_token
      DNS_PROVIDER: cloudflare
      DOMAIN: example.com
      ALLOWED_HOSTNAMES: home.example.com
    secrets:
      - homeddns_password
      - cloudflare_token

secrets:
  homeddns_password:
    file: ./secrets/homeddns_password
  cloudflare_token:
    file: ./secrets/cloudflare_token
```

## Kubernetes

Mount the Secret as a volume and point the `_FILE` settings at the files,
instead of passing the Secret with `envFrom`:

```yaml
containers:
  - name: homeddns
    env:
      - { name: AUTH_USERNAME, value: dyndns }
      - { name: AUTH_PASSWORD_FILE, value: /secrets/auth_password }
      - { name: CLOUDFLARE_API_TOKEN_FILE, value: /secrets/cloudflare_api_token }
    volumeMounts:
      - { name: secrets, mountPath: /secrets, readOnly: true }
volumes:
  - name: secrets
    secret:
      secretName: homeddns
      defaultMode: 0400
```

The files are named after the keys of the Secret. With the
[External Secrets Operator](https://external-secrets.io/) or the
[Vault Secrets Operator](https://developer.hashicorp.com/vault/docs/deploy/kubernetes/vso)
(which works with OpenBao), the operator creates that Secret from OpenBao or
Vault, and nothing else changes.

## OpenBao and Vault Agent

OpenBao Agent (`bao agent`) and Vault Agent log in to the secret store, keep
their token renewed, and render secrets into files with templates. HomeDDNS
then only reads the files. Run the agent as a sidecar in Kubernetes, or as a
service next to HomeDDNS on a server.

An agent configuration that writes one file per secret (the same options
work for Vault, with `vault agent`):

```text
auto_auth {
  method "kubernetes" {
    config = { role = "homeddns" }
  }
}

template {
  contents    = "{{ with secret \"kv/data/homeddns\" }}{{ .Data.data.auth_password }}{{ end }}"
  destination = "/secrets/auth_password"
  perms       = "0400"
}

template {
  contents    = "{{ with secret \"kv/data/homeddns\" }}{{ .Data.data.cloudflare_token }}{{ end }}"
  destination = "/secrets/cloudflare_api_token"
  perms       = "0400"
}
```

and HomeDDNS settings that point at those files:

```sh
AUTH_PASSWORD_FILE=/secrets/auth_password
CLOUDFLARE_API_TOKEN_FILE=/secrets/cloudflare_api_token
```

HomeDDNS does not talk to OpenBao or Vault itself, so authentication, token
renewal and the choice of secrets engine stay in the agent's configuration.

## Rotating secrets

HomeDDNS reads the `*_FILE` files once, at startup. After you change a secret,
restart HomeDDNS; it starts in well under a second, and routers retry a
missed update anyway:

- Docker / Compose: `docker compose restart homeddns`
- systemd: `sudo systemctl restart homeddns`
- Kubernetes: `kubectl rollout restart deployment/homeddns`, or let a
  controller such as [Reloader](https://github.com/stakater/Reloader) restart
  the Deployment when its Secret changes
- OpenBao or Vault Agent: run the restart from the template's `exec` (or
  `command`) option, so a rendered change restarts HomeDDNS

For short-lived AWS credentials, prefer the AWS SDK's own credential chain
(IRSA on EKS, an instance role, or `AWS_WEB_IDENTITY_TOKEN_FILE`) over
`AWS_ACCESS_KEY_ID_FILE`: the SDK renews those credentials itself, without a
restart.
