# Proposal

## Why

`server.Run` calls `ServeTLS(listener, certFile, keyFile)`, which reads
the key pair once at startup. When the Home Assistant Let's Encrypt
add-on renews `/ssl/fullchain.pem`, HomeDDNS keeps serving the old
certificate until someone restarts it. After at most 90 days the
certificate has expired and routers that verify it stop updating —
silently, because a router's error never reaches HomeDDNS. This is the
default HTTPS setup of the add-on, and nothing in the documentation says
a restart is needed. Issue #32.

## What Changes

- While running, HomeDDNS notices that the certificate or key file has
  been replaced and uses the new pair for connections made from then on;
  open connections keep the certificate they started with, as TLS
  requires.
- A replacement that cannot be loaded — half-written files during a
  renewal, a key that does not match the certificate — is not served:
  HomeDDNS keeps the last good pair, logs a warning and tries again on
  the next connection.
- A certificate or key that cannot be read at startup still stops the
  server, as before.
- The add-on and settings documentation drop the implied restart.

## Capabilities

### Modified Capabilities

- `server-runtime`: "Native TLS" gains reloading a replaced certificate,
  keeping the previous one when the replacement is broken.

## Impact

- `internal/server/tlscert.go` (new): the reloading certificate source.
- `internal/server/server.go`: `Run` serves with
  `tls.Config.GetCertificate` instead of file names.
- `internal/server/tlscert_test.go`, `server_test.go`: reload, broken
  replacement and an end-to-end renewal while serving.
- `docs/addon.md`, `docs/settings.md`: renewals need no restart.
- `CHANGELOG.md`: an entry under `Unreleased` → `Fixed`.
