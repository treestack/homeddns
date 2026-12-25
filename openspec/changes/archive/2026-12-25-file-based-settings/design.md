# Design

## Context

All settings, including provider credentials, are read through one lookup,
`provider.Settings` (`config.NewSettings`): options file first, then the
environment. Providers read their settings only through it, and
`config.Load` copies `AUTH_USERNAME` and `AUTH_PASSWORD` out of it once. See
proposal.md for the motivation.

## Goals / Non-Goals

**Goals:**
- Secrets can come from files for the server and every provider without
  changing any provider.
- The lookup stays a plain `func(name string) string`, and reads the file at
  lookup time, so a later change can re-read secrets (`reload-secret-files`).

**Non-Goals:**
- File variants for non-secret settings, a directory-of-files mode, or
  fetching secrets from a secrets service.
- Reloading: nothing in this change re-reads a file after startup.
- A `_FILE` option in the Home Assistant add-on: it has no secrets mount.

## Decisions

**A fixed list of secret names, not a suffix rule for every setting.** The
lookup treats `<NAME>_FILE` specially only for the nine names in the spec.
Alternative: any setting. Rejected: `PORT_FILE` or `LOG_LEVEL_FILE` solve
nothing and widen the surface.

**Resolve in `NewSettings`.** For a listed name, a non-empty direct value
wins the lookup as before; otherwise the lookup reads the file named by
`<NAME>_FILE`. Both names go through the same options-then-environment
merge, so `<NAME>_FILE` also works as an add-on option key or environment
variable. Alternative: resolve in each provider. Rejected: every provider
and the server would repeat it.

**Validate once at startup, separately from the lookup.** The lookup cannot
return an error, so `config.Load` first runs a check over the nine names:
both forms set is an error, an unreadable or empty file is an error naming
the setting and path. After that the lookup returns an empty string if a
file later disappears. Alternative: change `Settings` to return `(string,
error)`. Rejected: it touches every provider and test for no gain now. The
reload change uses the same file reader with its error.

**Trim trailing line breaks only.** Agent templates and `echo` add a final
newline; secrets may legitimately contain other whitespace. Alternative:
`strings.TrimSpace`, rejected because it would silently change a password
with a leading or trailing space.

**Both forms set is an error.** Silent precedence hides misconfiguration.
This differs from options-over-environment precedence, which exists for the
add-on and stays as it is.

## Risks / Trade-offs

- A file that disappears after startup makes the lookup return an empty
  string → providers are created at startup and keep their credentials, and
  `reload-secret-files` defines the behaviour afterwards.
- A path in an error message can reveal where secrets are kept → accepted;
  the path is not a secret, and the error is needed to diagnose mounts.
- A secret file readable by other users → documented; HomeDDNS does not
  check modes.
