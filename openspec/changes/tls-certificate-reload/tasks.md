# Tasks

## 1. A certificate source that reloads

- [x] 1.1 Add `internal/server/tlscert.go` with a type that loads the
  key pair once, hands it out for handshakes, and reloads it when size
  or modification time of either file changed, keeping the last good
  pair on failure.
- [x] 1.2 Add `internal/server/tlscert_test.go`: the first load fails on
  a missing or mismatched pair; an unchanged pair is not reloaded; a
  replaced pair is served; a broken replacement keeps the previous pair
  and logs a warning naming the file. Run
  `mise run test ./internal/server/...`.

## 2. Serve through it

- [x] 2.1 Let `Run` build the source before serving and pass it as
  `tls.Config.GetCertificate`, returning an error that names the file
  when the first load fails; `mise run test ./internal/server/...`
  passes, the existing `TestRunWithTLS` included.
- [x] 2.2 Add an end-to-end test that replaces the files while `Run`
  serves and sees the renewed certificate on a fresh connection.

## 3. Documentation

- [x] 3.1 Say in `docs/addon.md` (HTTPS) and `docs/settings.md` that a
  renewed certificate is picked up without a restart, and add a `Fixed`
  entry to `CHANGELOG.md` naming the Let's Encrypt renewal case.

## 4. Verification

- [x] 4.1 Run `mise run fmt:check && mise run test && mise run test:race`
  and `mise exec -- go vet ./...`; all pass.
- [x] 4.2 `openspec validate tls-certificate-reload --strict` passes and
  every scenario of "Native TLS" has a test.
