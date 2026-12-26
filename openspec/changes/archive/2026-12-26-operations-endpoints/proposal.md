# Proposal

## Why

Running HomeDDNS today means opening the status page to find out whether a router has stopped updating. Nothing can alert on it. Docker users get no container health check, because the distroless image has no shell, curl or wget. And the docs advise restricting access with a NetworkPolicy without shipping one, which matters for `STATUS_USER_HEADER`: any pod that can reach HomeDDNS through a trusted range could claim any user.

## What Changes

- New `GET /metrics` in the Prometheus text format, behind the same Basic Auth as `/status`:
  - last update time, last change time and last result per hostname
  - update responses counted by result word
  - failed logins and blocked (429) requests
  - build info with the version, and the server start time
- `GET /status` answers JSON instead of HTML when the request asks for `application/json`, with the same data as the page plus the version.
- New `homeddns health` command: requests `/health` on the local server and exits 0 if the answer is 200, else 1. The release image declares it as its Docker `HEALTHCHECK`.
- New optional kustomize component `deploy/kubernetes/components/network-policy`. It allows ingress to the HomeDDNS pod only from the ingress controller's namespace (`kube-system` by default, for k3s Traefik).
- CI validates the component together with the base, like the overlays.

## Capabilities

### New Capabilities

- `metrics`: the Prometheus endpoint, its series and their meaning.

### Modified Capabilities

- `authentication`: `/metrics` requires Basic credentials like `/status`.
- `status-dashboard`: JSON representation of the status page.
- `cli`: the `health` command.
- `release-artifacts`: the container image declares a health check.
- `kubernetes-deployment`: the NetworkPolicy component, and validation of components.

## Impact

- Code:
  - `internal/server`: `/metrics`, JSON status, counters wired in.
  - New `internal/metrics`: counters and text exposition.
  - `internal/update` and `internal/auth`: increment the counters.
  - `main.go`: the `health` command and help text.
- Image: `Dockerfile` gets `HEALTHCHECK`. The add-on image is unchanged, since the Supervisor ignores Docker health checks.
- Kubernetes: new component directory. `mise.toml` `lint:k8s` also renders base plus each component.
- Docs: `docs/api.md` (metrics, JSON status, health command), `docs/installation.md` (Compose health check, NetworkPolicy component), `CHANGELOG.md`.
- No new dependencies. The Prometheus format is written by hand.
