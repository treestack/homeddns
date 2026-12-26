# Design

## Context

`internal/server` wraps `/status` and every update endpoint with the same
`auth.Middleware`, which checks the failed-login limit and then Basic
credentials. `clientip.Resolver` already knows the trusted proxies, but only
uses them internally to resolve `X-Forwarded-For`. See proposal.md for the
motivation and specs/authentication for the behaviour.

## Goals / Non-Goals

**Goals:**
- Let an authenticating reverse proxy vouch for the dashboard user.
- Fail safe: any misconfiguration falls back to Basic Auth, never to an
  open page.

**Non-Goals:**
- Checking which user the proxy let in (no allow list): the proxy decides
  who may log in.
- Native WebAuthn/passkeys in HomeDDNS.
- An add-on option.

## Decisions

- **Extend `auth.Middleware` instead of adding a second middleware.**
  `auth.Config` gets a `UserHeader string` field. The order is: limit check
  → user header (if configured, peer trusted, value non-empty) → Basic
  credentials. One middleware keeps the 429 behaviour and the 401 response
  identical on both paths. `server.Handler` sets `UserHeader` only for the
  `/status` handler; update endpoints get the field empty, so the header
  can't reach them by mistake.
- **Trust is decided on the TCP peer, not the resolved client.** The
  question is "did a trusted proxy set this header?", which is answered by
  the direct peer. `clientip.Resolver` gets an exported
  `PeerTrusted(*http.Request) bool` that reuses the existing prefix check.
  Alternative considered: a separate trusted list for the header
  (`STATUS_USER_HEADER_PROXIES`). Rejected as more configuration for little
  gain: the proxy that forwards `X-Forwarded-For` is the same proxy that runs
  `forwardAuth`.
- **Header success does not reset the failure counter.** Only a correct
  password proves the client stopped guessing; a header login must not
  become a way to clear the block.
- **Validate the header name at startup** (letters, digits, `-`) so a
  typo such as `Remote User` fails loudly instead of silently never
  matching. It's stored in canonical form (`textproto.CanonicalMIMEHeaderKey`).
- **Log the user at debug level only.** A username is not a secret, but
  logging it on every page refresh at info would be noise.

## Risks / Trade-offs

- [`TRUSTED_PROXIES` covers more than the proxy, e.g. the whole pod network
  `10.42.0.0/16`] → any pod in that network can send the header directly to
  the Service. The README says so and recommends keeping the range tight or
  limiting access with a NetworkPolicy.
- [The proxy passes a client-supplied header through] → the README example
  lists the header in `authResponseHeaders`, which makes Traefik overwrite it
  with the auth server's value, and tells operators to check that
  `/status` without a proxy login redirects to the login page.
- [A route without `forwardAuth` reaches `/status`] → the README example
  uses a dedicated `PathPrefix(`/status`)` route; Traefik gives the longer
  rule priority over the catch-all update route.

## Migration Plan

None. The setting defaults to unset, which keeps today's behaviour.
Rollback means unsetting the variable.
