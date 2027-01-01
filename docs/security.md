# Security

- **Always set `ALLOWED_HOSTNAMES`.** Without it, anyone with the password
  can point any name in your zones anywhere.
- **Use a long random password** and HTTPS whenever updates cross the
  internet. After 10 failed logins within 15 minutes, a client is blocked
  for 15 minutes.
- **Give the provider credentials as little as possible:** for Route53, the
  [policy](providers.md#aws-route53) limited to your zone; for Cloudflare, a
  token limited to DNS edits in your zone; for netcup, the API key can be
  deleted in the CCP at any time.
- Secrets are never written to the log.

Found a vulnerability? Please report it privately, see
[SECURITY.md](https://github.com/treestack/homeddns/blob/main/SECURITY.md).

## Failed logins

Failed logins are counted per client (see
[Reaching HomeDDNS](reaching.md#client-address-behind-a-proxy): behind a
trusted proxy, per real client, so one misconfigured router does not lock out
the others). An IPv4 client is counted by its address, an IPv6 client by its
/64 network, because one host can use any address in it. After 10 failures
within a fixed 15-minute window, further requests from that client are
answered with `429` and `Retry-After: 900`, even with the correct password,
until the window ends. A successful login resets the count. The counters are
kept in memory, at most 4096 clients, so a restart clears them.
Each failed login and each blocked request is logged as a warning with the
client address, never with the credentials they sent.

The password is compared as plain text (a value that looks like a hash is not
interpreted as one), in constant time. The same login protects `/status`, unless
[`STATUS_USER_HEADER`](api.md#behind-an-authenticating-proxy) lets a trusted
proxy log you in; only `/health` is open.

## Verifying a release

The release checksums and both images are signed keylessly with
[cosign](https://github.com/sigstore/cosign) by the release workflow:

```sh
ID='^https://github\.com/treestack/homeddns/\.github/workflows/release\.yml@refs/tags/v'
ISSUER=https://token.actions.githubusercontent.com

sha256sum --check --ignore-missing checksums.txt
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"

cosign verify ghcr.io/treestack/homeddns:0.10.0 \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"
cosign verify ghcr.io/treestack/homeddns-addon:0.10.0 \
  --certificate-identity-regexp "$ID" --certificate-oidc-issuer "$ISSUER"
```

Each release archive also has an SPDX SBOM.
