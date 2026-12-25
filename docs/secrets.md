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

## Reloading rotated secrets

HomeDDNS checks the files of the `*_FILE` settings every
`SECRET_RELOAD_INTERVAL` seconds (default 10, `0` turns it off) and applies
changes without a restart: the server's login (`AUTH_USERNAME`,
`AUTH_PASSWORD`) and the provider credentials. This is what makes rotated and
short-lived secrets work, for example dynamic AWS credentials from the
[OpenBao](https://openbao.org/) or Vault AWS secrets engine, which the agent
renews into the files before they expire.

How it behaves:

- **The files are polled, not watched.** HomeDDNS reads them every interval
  and compares the content; it does not use file system events or
  modification times. That also works for symbolic-link swaps (Kubernetes),
  files renamed into place (secret agents) and network file systems. Lower
  the interval for faster rotations.
- **Only `*_FILE` settings are reloaded.** A secret given directly, a
  `_FILE` variable added later, and every other setting (`PORT`, `DOMAIN`,
  `ALLOWED_HOSTNAMES`, ...) need a restart.
- **A change is applied when two checks in a row see the same new content.**
  Secrets that consist of several files (the AWS key and secret key, the three
  netcup values, username and password) are often written one after another;
  HomeDDNS waits until they are complete instead of using half of a rotation.
  A rotation therefore takes effect after one to two intervals.
- **Running updates are not interrupted.** They finish with the old
  credentials; new requests use the new ones. The failed-login counters and
  the status page are kept.
- **A bad file never replaces working credentials.** If a file is missing,
  unreadable or empty, or a provider cannot be created from the new values,
  HomeDDNS keeps using the old credentials, logs a warning that names the
  setting and the file (once per problem, never a value) and tries again at
  the next check. When the file is fixed, the change is applied and logged.
- **New credentials are not tested against the DNS provider.** If the DNS
  provider rejects them, updates answer `911` and the log shows the provider
  error until the file holds working credentials; HomeDDNS does not go back to
  the old ones.
- Each reload is logged at info level (`reloaded secrets`) with the names of
  the settings that changed, never their values.

With Kubernetes secret volumes, the kubelet updates the mounted files by
replacing a symbolic link, which HomeDDNS detects like any other change. A
Secret mounted with `subPath` is never updated by Kubernetes; mount the whole
volume as in the example above.
