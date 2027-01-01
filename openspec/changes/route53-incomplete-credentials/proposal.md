# Proposal

## Why

`loadConfig` uses the static keys only when `AWS_ACCESS_KEY_ID` *and*
`AWS_SECRET_ACCESS_KEY` are set. With only one of them — a typo, a
forgotten `_FILE`, a secret that did not reach the container — HomeDDNS
says nothing and quietly falls back to the AWS default chain: the
environment, `~/.aws`, an instance or pod role. It then runs with
credentials and permissions nobody chose for it, and the mistake only
shows up as a confusing `credentials_rejected`, or not at all. Issue #56.

## What Changes

- Exactly one of the two settings set is a configuration error: startup
  fails with a message naming the setting that is missing, including its
  `_FILE` variant.
- Both set keeps working as before (static credentials), and neither set
  keeps using the standard AWS chain, which is how IRSA and instance
  roles are meant to be used.
- The error names settings only, never a key or any part of one.

## Capabilities

### Modified Capabilities

- `provider-route53`: the "Credentials" requirement gains the rule that
  half a key pair fails startup, with a scenario.

## Impact

- `internal/provider/route53/route53.go`: `loadConfig` checks the pair.
- `internal/provider/route53/config_test.go`: tests for both halves and
  for the unchanged cases.
- `docs/providers.md`: the settings table says what happens with only one
  of the two.
- `CHANGELOG.md`: an entry under `Unreleased` → `Changed`, since a setup
  that accidentally relied on the fallback now fails to start.
