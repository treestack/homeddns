# Design

## Context

`main.go` creates one provider at startup and passes it to `update.Service`;
`server.Handler` builds `auth.Middleware` once with the username and password
as constants (it hashes them at construction). Providers read their settings
only at creation. After `file-based-settings`, the settings lookup reads
`<NAME>_FILE` files at lookup time and a file reader exists that reports
errors. See proposal.md for the motivation.

## Goals / Non-Goals

**Goals:**
- Rotated secret files take effect without a restart or a dropped request.
- A bad file never takes the running server down or leaves it without
  credentials.
- Standard library only.

**Non-Goals:**
- Reloading non-secret settings, direct-value secrets or newly added `_FILE`
  settings.
- Checking new credentials against the DNS service, or falling back to the
  old credentials when the DNS service rejects the new ones.
- inotify/fsnotify watching.

## Decisions

**Polling with a content comparison, not file events.** A `time.Ticker`
goroutine reads each watched file and compares the content with what is in
use. Kubernetes secret volumes change by swapping a symlink, and agents
rename files into place, which makes event watching fragile (watch the
directory, handle `..data`, platform differences) and needs a dependency.
Reading a few tiny files every 10 seconds costs nothing. Alternative:
fsnotify, rejected for those reasons.

**Settle over two polls.** A new content set is applied when two consecutive
polls read it. This handles secrets spread over several files (AWS key pair,
netcup's three values, username and password) that an agent renders one after
another, at the price of a delay of up to two intervals. Alternative:
apply at once and self-heal on the next poll; rejected because a half-rotated
pair would cause failing updates or 401s in between.

**A snapshot settings lookup for creating the provider.** The watcher builds
a `provider.Settings` that returns the values it just read for the watched
names and delegates all other names to the normal lookup, so the provider is
created from exactly the content that settled, not from a second read.

**A reloading provider wrapper.** A `provider.Provider` implementation holds
the current provider behind an atomic pointer with a count of running calls.
Each call takes the current one, increments its count and decrements it when
done. A swap installs the new provider and marks the old one retired; the
last call to finish (or the swap itself, if none is running) closes it. The
wrapper's `Close` retires the current provider. `update.Service` sees only a
`Provider`, so nothing above it changes. A request that makes several calls
(the stale-record read, then delete) may see two providers across a swap; both
hold valid credentials, and the delete is conditional on the value read.
Alternative: lock around every call, rejected because it would block updates
behind a slow provider call during a swap.

**Authentication through a replaceable credential source.** `auth.Config`
takes an object that returns the current expected digests instead of fixed
strings; the watcher stores new digests atomically. The limiter is not
touched, so failure counters survive.

**Apply all or nothing.** The username, password and provider are updated
together after the new provider was created successfully. If the provider
cannot be created, neither the provider nor the server credentials change.

## Risks / Trade-offs

- New credentials that the DNS service rejects cause `911` until fixed →
  documented; no DNS call at reload by design (spec); the corrected file is
  applied automatically.
- A rotation takes up to two intervals to take effect → the interval is a
  setting; credentials from agents normally overlap old and new validity.
- A goroutine and a wrapper add concurrency to a program that had none
  around its provider → race-detector tests for swap during running calls,
  swap during shutdown, and release exactly once.
- A secret rendered empty by a failing agent keeps the old value forever →
  the warning is logged once per distinct failure, and the old credentials
  are what the agent last managed to write.

## Migration Plan

Reloading starts only for settings given as `<NAME>_FILE`, so existing
deployments change nothing. Setting `SECRET_RELOAD_INTERVAL=0` restores the
read-once behaviour.
