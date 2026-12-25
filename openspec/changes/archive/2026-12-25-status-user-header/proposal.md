# Proposal

## Why

The status page is protected by the same Basic Auth credentials as the
router endpoints. Operators who run HomeDDNS behind an authenticating reverse
proxy (Traefik `forwardAuth` with Authelia, Authentik, Pocket ID + tinyauth,
oauth2-proxy) want to log in to the dashboard with that proxy, for example
with a passkey, instead of typing the router password into a browser
prompt. Implementing WebAuthn in HomeDDNS itself would need scripts,
persistent credentials and sessions; trusting the proxy's user header gives
the same result with a few lines.

## What Changes

- New optional setting `STATUS_USER_HEADER` (default: unset, feature off).
  When set, a request to `/status` that comes directly from a trusted proxy
  (`TRUSTED_PROXIES`) and carries a non-empty value in that header is
  authenticated without Basic credentials.
- Without the header, or when the request does not come from a trusted
  proxy, `/status` keeps requiring Basic Auth exactly as today.
- The header is never honoured on the update endpoints.
- An invalid header name fails startup.
- The setting is environment-only; it is not an add-on option, since the
  add-on has no proxy in front of it.
- README: new section on putting the status page behind an authenticating
  proxy, with a Traefik `forwardAuth` example.

No breaking changes: with the setting unset, behaviour is unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `authentication`: the Basic Auth requirement gains an exception for
  `/status` requests authenticated by a trusted proxy's user header; new
  requirements describe that header and its validation.
- `configuration`: the list of settings and defaults gains
  `STATUS_USER_HEADER`.

## Impact

- `internal/config`: read and validate `STATUS_USER_HEADER`.
- `internal/clientip`: expose whether a request's TCP peer is a trusted
  proxy.
- `internal/auth`: accept the header in the middleware used for `/status`.
- `internal/server`: pass the header setting to the `/status` middleware
  only.
- `README.md`: settings table and status page section.
- No new dependencies; no change to the add-on or the Kubernetes manifests.
