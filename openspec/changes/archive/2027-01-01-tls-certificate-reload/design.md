# Design

## Context

See proposal.md — Why. `http.Server.ServeTLS` loads the key pair once; to
serve a renewed certificate the server must ask for it again. The target
setup is the Home Assistant add-on with `/ssl` mounted read-only and the
Let's Encrypt add-on renewing the files in place, roughly every 60 days,
with no signal to HomeDDNS. Kubernetes cert-manager and a plain Docker
setup with an external ACME client behave the same way.

## Goals / Non-Goals

- Goal: a renewed certificate is served without a restart, with no new
  setting to turn it on and no new dependency.
- Goal: a renewal that is caught half-written never takes the server
  down and never serves a mismatched pair.
- Non-Goal: watching the filesystem (inotify), polling in the background,
  OCSP stapling, or reloading anything else (the port, the provider).
- Non-Goal: telling routers that the certificate changed; TLS handles it.

## Decisions

**Reload on demand, from `tls.Config.GetCertificate`.** Go calls it per
handshake, which is exactly when a fresh certificate matters and where an
error can be reported without affecting connections that already stand.
The alternative, a ticker reloading in the background, adds a goroutine
and a period to choose, and would still have to hand the result to the
handshake through the same lock.

**Decide by size and modification time of both files, not by content.**
A `stat` of two files per handshake is cheaper than reading them, and
HomeDDNS sees a handful of handshakes per hour. Content hashing would
catch a replacement that keeps size and timestamp; nothing that renews
certificates does that. The stamp is taken *before* loading, so a file
changing during the load is noticed again next time rather than missed.

**Keep the last good pair when loading fails.** Renewal writes the
certificate and the key as two files, so a handshake in between can see a
new certificate with an old key. `tls.LoadX509KeyPair` rejects that pair,
and serving the previous certificate is better than failing the
handshake: the old one is still valid until it expires. The failure is
logged once per attempt, so a permanently broken pair is visible in the
log rather than silent.

**Fail at startup as before.** The first load happens in `Run`, before
the listener serves, so an unreadable certificate still stops the server
with an error naming the file, which is what the add-on documents.

## Risks / Trade-offs

- A `stat` of two files on every handshake → negligible at this traffic;
  keep-alive means most requests do not handshake at all.
- A broken pair that is never fixed keeps serving an expiring
  certificate until it expires → a warning per handshake attempt in the
  log, and the error names the file.
- Clock or timestamp granularity could in theory hide a replacement made
  within the same timestamp tick and with the same size → certificate
  files differ in size in practice, and renewals are minutes apart, not
  nanoseconds.

## Migration Plan

None: the behaviour changes on upgrade, needs no setting and no change
to existing deployments. Rolling back to the previous version restores
the restart-to-renew behaviour.
