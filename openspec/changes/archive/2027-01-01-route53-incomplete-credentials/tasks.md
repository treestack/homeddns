# Tasks

## 1. Refuse half a key pair

- [x] 1.1 Add tests to `internal/provider/route53/config_test.go`: with
  only `AWS_ACCESS_KEY_ID` and with only `AWS_SECRET_ACCESS_KEY`,
  `loadConfig` returns an error naming the missing setting and its
  `_FILE` variant, and the error text holds neither value; both set and
  neither set keep their current behaviour. Run
  `mise run test ./internal/provider/route53/...` and see the two new
  cases fail.
- [x] 1.2 Let `loadConfig` return that error; the package tests pass,
  including the existing default-chain and settings-win-over-environment
  tests.

## 2. Documentation

- [x] 2.1 Say in the `docs/providers.md` settings table that one of the
  two alone stops the server, and add a `Changed` entry to `CHANGELOG.md`
  describing which setups now fail at startup and what to do. Verify both
  read as user instructions, not as a code description.

## 3. Verification

- [x] 3.1 Run `mise run fmt:check && mise run test && mise run test:race`
  and `mise exec -- go vet ./...`; all pass.
- [x] 3.2 `openspec validate route53-incomplete-credentials --strict`
  passes and both new scenarios have a test.
