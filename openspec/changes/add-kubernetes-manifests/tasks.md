# Tasks

## 1. Manifests

- [x] 1.1 Write the base (Deployment with hardened pod, probes, resources; ClusterIP Service; image pinned to `0.1.0`) and the overlays `netcup` and `route53` (secretGenerator from `secret.env`, committed `secret.env.example`, IRSA ServiceAccount); ignore `secret.env`; verify every overlay renders with `kubectl kustomize`
- [x] 1.2 Pin kubeconform in mise and add `lint:k8s` (render each overlay, validate strictly); add it to CI; verify it passes, and fails on a deliberately misspelled field

## 2. Release coupling

- [x] 2.1 Add a release-workflow step that fails when the base image tag differs from the pushed tag; verify the check script with a matching and a mismatching tag locally, and with actionlint

## 3. Smoke test and docs

- [ ] 3.1 Deploy the netcup overlay to a local kind cluster in a namespace enforcing the `restricted` Pod Security Standard, with dummy credentials; verify the pod is admitted and becomes ready, and `/nic/update` answers through the Service; delete the cluster
- [ ] 3.2 README: deploying with kustomize (local overlay and remote base), IRSA, Ingress with `TRUSTED_PROXIES`, and the image bump in the release steps; verify names and paths match the manifests
