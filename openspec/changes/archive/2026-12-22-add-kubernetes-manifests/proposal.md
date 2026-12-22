# Proposal

## Why

HomeDDNS is often run in a home-lab Kubernetes cluster. Users currently have to write their own manifests and work out the security settings, the health probes and how AWS credentials reach the pod.

## What Changes

- Kustomize manifests in `deploy/kubernetes/`: a base with a hardened Deployment and a ClusterIP Service, and two example overlays, `netcup` and `route53` (with an IRSA ServiceAccount).
- Credentials come from a Secret generated from a local, gitignored env file; an example env file per overlay is committed.
- The image tag in the base is pinned to the current release; the release workflow fails if it does not match the tag being released.
- A mise task renders every overlay and validates it against the Kubernetes schemas; CI runs it.
- README: deploying with kustomize, exposing the Service through an Ingress with `TRUSTED_PROXIES`, and IRSA setup.

## Capabilities

### New Capabilities
- `kubernetes-deployment`: the Kubernetes manifests shipped with the project, their security settings, configuration and how they track releases.

### Modified Capabilities

None.

## Impact

- New files under `deploy/kubernetes/`; `.gitignore` for the local env files.
- `mise.toml`: kubeconform pinned, task `lint:k8s`; `.github/workflows/ci.yml` and `release.yml` gain a step each.
- README section on Kubernetes.
- No change to the program or the image.
