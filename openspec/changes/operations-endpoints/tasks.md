# Tasks

## 1. Counters and metrics endpoint

- [x] 1.1 Create `internal/metrics` with nil-safe atomic `Counters` (updates per result word, failed logins, blocked requests) and `Write`, which renders the text format: HELP/TYPE lines, label escaping, per-hostname gauges from status entries, build info, start time. Verify with unit tests: each scenario of the `metrics` delta's per-hostname, counter and build requirements, plus escaping of `"`, `\` and newline in a label value.
- [x] 1.2 Count update results in `server.updateHandler`, and failed logins and 429s in `auth.Middleware` through a new `auth.Config.Metrics`. Verify with server and auth tests that one `good` and two `nohost` responses, and one wrong password, give the expected counter values, and that 401/405/429 responses add no update count.
- [x] 1.3 Add `GET`/`HEAD /metrics` behind Basic Auth (no user header) in `server.Handler`, with `server.Config.Metrics` created in `main.go`. Verify with server tests: 200 with the right content type after login, 401 without credentials even with a proxy user header from a trusted proxy, 405 for `POST`.
- [x] 1.4 Document `/metrics` in `docs/api.md`: the series, a Prometheus scrape config with `basic_auth`, and an example alert for a router silent for 6 hours. Verify the YAML parses with `yq`.

## 2. JSON status

- [x] 2.1 Build one status view and render it as HTML or JSON, depending on `Accept` (JSON when it names `application/json` and not `text/html`). Send `Vary: Accept` and `Cache-Control: no-store` on both. Verify with server tests for every scenario of "Status as JSON", and that the HTML tests still pass.
- [x] 2.2 Document the JSON status in the Status page section of `docs/api.md` with a `curl` example and the field list. Verify the example matches the test output.

## 3. Health command and image health check

- [x] 3.1 Add `homeddns health` to `main.go` (`--port`, `PORT`, `SSL`, 5 s timeout, `InsecureSkipVerify` for TLS with a comment why, exit 0/1, reason on stderr) and to the help text. Verify with tests against an `httptest` server (HTTP and TLS with a certificate for another name), a closed port, and a run with no other settings.
- [x] 3.2 Add `HEALTHCHECK` in exec form to `Dockerfile`. Verify with `mise run release:snapshot`, then `docker run` the snapshot image with a fake provider setting and check that `docker inspect` reports healthy, or note that this check was skipped if no Docker is available.
- [x] 3.3 Document `homeddns health` in the command line section of `docs/api.md`, and the health check plus the `PORT`-not-`--port` note in the Compose section of `docs/installation.md`. Verify the Compose snippet parses with `yq`.

## 4. NetworkPolicy component

- [ ] 4.1 Create `deploy/kubernetes/components/network-policy/` (`kustomization.yaml` with `kind: Component`, `networkpolicy.yaml` allowing ingress on port `http` only from namespace `kube-system`). Verify `kubectl kustomize` of a temporary kustomization with base plus component renders a valid NetworkPolicy.
- [ ] 4.2 Extend `lint:k8s` in `mise.toml` to render base plus each component through `kubeconform`. Verify `mise run lint:k8s` passes, and fails after a deliberate typo in the component (then revert the typo).
- [ ] 4.3 Document the component in `docs/installation.md`: enabling it, patching the namespace, allowing a monitoring namespace, the probe/CNI note. Point the `TRUSTED_PROXIES` warning in `docs/api.md` to it. Verify the YAML snippets parse with `yq`.

## 5. Changelog and verification

- [ ] 5.1 Add `Added` entries to `CHANGELOG.md` for `/metrics`, JSON status, `homeddns health` with the image health check, and the NetworkPolicy component. Verify they sit under `Unreleased` next to the status page version entry.
- [ ] 5.2 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...`, `mise run vuln`, `mise run lint:k8s`, `mise run release:check` and `openspec validate operations-endpoints --strict`. Verify all pass.

## Workflow follow-up

- Archive the change (sync deltas into `openspec/specs/`, creating `openspec/specs/metrics`).
- Open a pull request together with the status page version commits, after the maintainer's OK.
- Dismiss the expected CodeQL `InsecureSkipVerify` alert with the reason from design.md, after the maintainer's OK.
