# Design

## Context

- `status.Store` already holds, per hostname, the last result, the addresses, the last update and the last change (at most 256 entries). `/status` renders it as HTML through `statusHandler`.
- `server.Handler` builds the mux. `updateHandler` calls `update.Service.Apply` and writes the response word. `auth.Middleware` decides 401 and 429.
- `main.go` dispatches the commands `server`, `update`, `version` and `help`. `config.Load` needs a valid `DNS_PROVIDER`, and the server needs credentials.
- The release image is `distroless/static:nonroot`, with no shell or HTTP client. The kustomize base has a Deployment and a Service. `lint:k8s` renders each overlay with its example env file.

## Goals / Non-Goals

**Goals:**
- Alerting on stale or failing routers without new dependencies.
- A machine-readable status for tools that don't speak Prometheus.
- A container health check that works in the distroless image.
- A ready-made NetworkPolicy matching the advice in the docs.

**Non-Goals:**
- Request latency histograms, Go runtime and process metrics. Traffic is a few requests an hour, so they say nothing.
- A separate metrics port or metrics without login.
- Restricting egress in the NetworkPolicy, since provider API addresses change.
- A health check in the Home Assistant add-on. The Supervisor has its own watchdog.

## Decisions

### Counters in a small `internal/metrics` package

`metrics.Counters` holds atomic counters:
- updates per result word, kept in a fixed map built at start for the five words
- failed logins
- blocked requests

A nil `*Counters` is a valid no-op, so tests and the `update` command need no setup.
- **Updates:** counted in `server.updateHandler` after `Apply`. That one place sees every response word, including `notfqdn` and `nohost`, which never reach the status store.
- **Logins:** `auth.Config` gets `Metrics *metrics.Counters`, and the middleware increments it where it logs a failed login or a blocked request today.
- **Rendering:** `metrics.Write(w, counters, entries, version, started)` writes the text format, so `/metrics` stays a thin handler.
### Hand-written exposition instead of a Prometheus library (deliberate)

This was decided on purpose, with the maintainer, after weighing `prometheus/client_golang`:

- **What the library would give:**
  - Go runtime and process metrics (`go_*`, `process_resident_memory_bytes`, file descriptors).
  - A format maintained by the Prometheus project, including OpenMetrics negotiation.
  - Familiarity for anyone who has instrumented Go before.
- **Why we don't take it now:**
  - Most series are derived from the status store at scrape time. They would need a custom `Collector`, which is about as much code as writing the lines directly. The library would only simplify the three plain counters.
  - It adds about half a dozen modules (`client_model`, `common`, `procfs`, `protobuf`, `xxhash`, …) for Dependabot and govulncheck to track. AGENTS.md asks for a reason for each new dependency, and correct formatting alone is not one.
  - The text format (version 0.0.4) has been stable for over ten years. What we need of it is small: `# HELP`/`# TYPE` lines, samples, and escaping of `\`, `"` and newline in label values. Tests pin all of it.
- **When to revisit:** if we want runtime or process metrics, or the number of series grows beyond what the store provides. Then switch to `client_golang` with a custom collector for the store, plus its standard Go and process collectors. The metric names in the spec stay the same, so dashboards and alerts survive the switch.
- *Also considered:* `VictoriaMetrics/metrics`, which has few dependencies and includes process metrics. It's not the standard, so if we take a library, it should be `client_golang`.

### `/metrics` behind the update credentials

It uses the same middleware as the update endpoints: Basic only, no proxy user header. Prometheus supports `basic_auth` in a scrape config. Failed scrapes count toward the login limit like any other failed login.
- *Alternative:* an open endpoint or a separate port. Rejected: it would publish hostnames and timestamps.

### JSON status by `Accept`

Return JSON when `Accept` names `application/json` and not `text/html`. Browsers always name `text/html`, so they keep getting the page. `curl -H 'Accept: application/json'`, Uptime Kuma and Home Assistant's `rest` sensor can all set the header. One handler builds a single view and then renders HTML or JSON, so the two can't drift apart. Every response sends `Vary: Accept`.
- *Alternative:* `?format=json` or `/status.json`. Rejected: one more route to authenticate (the user-header path check would need a second literal path). `Accept` is the HTTP way.

### `homeddns health` without `config.Load`

The command reads only `--port`/`PORT` (default 8053) and `SSL` (`true`/`1`, case-insensitive, as elsewhere). It requests `http(s)://localhost:<port>/health` with a 5-second timeout. With TLS it sets `InsecureSkipVerify`. The certificate is for the public name, the connection goes to its own process on loopback, and nothing secret is sent. A code comment explains this, since CodeQL will flag it.
- *Alternative:* full `config.Load`. Rejected: it fails without `DNS_PROVIDER` and credentials, and would log the configuration summary every 30 seconds.
- *Alternative:* verify against the system roots with `ServerName` from `CERTFILE`. Rejected: it's complex and fails for self-signed certificates, which the add-on and homelabs often use.

### `HEALTHCHECK` in `Dockerfile`

`HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 CMD ["/homeddns", "health"]`. This uses the exec form because distroless has no shell. `Dockerfile.addon` stays unchanged.

### NetworkPolicy as a kustomize component

`deploy/kubernetes/components/network-policy/` contains `kustomization.yaml` (`kind: Component`) and `networkpolicy.yaml`:
- `podSelector` is `app.kubernetes.io/name: homeddns`.
- `policyTypes` is `[Ingress]`.
- One `from` entry with `namespaceSelector` `kubernetes.io/metadata.name: kube-system`, on the named port `http`.

A component, rather than part of the base, keeps clusters without a policy-enforcing CNI, or with the ingress controller elsewhere, working unchanged. The docs show how to patch the namespace (for example `ingress-nginx`) and how to add a `from` for a monitoring namespace that scrapes `/metrics`. `lint:k8s` gets a second loop that writes a temporary kustomization with `resources: [base]` and `components: [<component>]` and runs it through `kubectl kustomize | kubeconform`.

## Risks / Trade-offs

- [`HEALTHCHECK` doesn't see a port set with `server --port N`] → The docs say to use `PORT` with Docker, or to override the health check.
- [Some CNIs block kubelet probes under a NetworkPolicy] → k3s and most CNIs allow traffic from the node. The docs mention allowing the node CIDR if probes fail after enabling the component.
- [Counters reset on restart] → This is normal for Prometheus counters; `rate()` and `increase()` handle resets. Per-hostname gauges vanish until each router's next update, the same as on the status page.
- [Hostnames as label values] → At most 256 because of the status store bound, so the number of label values stays small.
- [CodeQL alert for `InsecureSkipVerify`] → This is expected. Dismiss it with the reason above, like the earlier alerts.
