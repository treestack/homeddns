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

## Verifying a release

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
