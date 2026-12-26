# kubernetes-deployment Specification

## Purpose

Defines the Kubernetes manifests that ship with HomeDDNS and how they are used.

## Requirements

### Requirement: Kustomize layout
The repository SHALL provide a kustomize base in `deploy/kubernetes/base` and the overlays `deploy/kubernetes/overlays/netcup` and `deploy/kubernetes/overlays/route53`. Each overlay SHALL render with `kubectl kustomize` without further files except its local env file, and SHALL be usable as a remote kustomize resource pinned to a release tag.

#### Scenario: Deploy the netcup example
- **WHEN** a user copies `secret.env.example` to `secret.env` in the netcup overlay, fills in the values and runs `kubectl apply -k deploy/kubernetes/overlays/netcup`
- **THEN** a HomeDDNS Deployment, Service and Secret are created and the pod becomes ready

#### Scenario: Remote base
- **WHEN** a user's own kustomization references `https://github.com/treestack/homeddns//deploy/kubernetes/base?ref=v0.2.0`
- **THEN** it renders the manifests of that release

### Requirement: Hardened pod
The pod SHALL run as UID and GID 65532 with `runAsNonRoot`, a read-only root filesystem, no privilege escalation, all capabilities dropped, the `RuntimeDefault` seccomp profile and no service account token unless an overlay needs one. It SHALL set CPU and memory requests and a memory limit.

#### Scenario: Restricted Pod Security Standard
- **WHEN** an overlay is applied in a namespace that enforces the `restricted` Pod Security Standard
- **THEN** the pod is admitted

### Requirement: Health probes
The Deployment SHALL use `/health` on the HTTP port for its readiness and liveness probes.

#### Scenario: Ready pod
- **WHEN** the server has started
- **THEN** the pod is reported ready

### Requirement: Service
The base SHALL expose the server through a ClusterIP Service on port 80, targeting container port 8053.

#### Scenario: In-cluster request
- **WHEN** another pod sends an update request to `http://homeddns.<namespace>.svc/nic/update`
- **THEN** HomeDDNS answers it

### Requirement: Credentials from a generated Secret
Settings and credentials SHALL be passed to the container as environment variables from a Secret that the overlay generates from a local env file. The env file SHALL be ignored by Git; an example file listing every setting of the overlay SHALL be committed.

#### Scenario: Secret not committed
- **WHEN** a user creates `secret.env` in an overlay
- **THEN** `git status` does not show it

### Requirement: Route53 with IRSA
The `route53` overlay SHALL create a ServiceAccount annotated with an IAM role ARN placeholder, run the pod with it and mount its token, select `aws_route53` and pass no static AWS keys.

#### Scenario: EKS with IRSA
- **WHEN** a user sets the role ARN annotation to a role allowed to change the zone and applies the overlay on EKS
- **THEN** the pod updates Route53 records without access keys in the Secret

### Requirement: Image pinned to the release
The base SHALL reference `ghcr.io/treestack/homeddns` with the tag of the current release. Releasing a version whose tag differs from the tag in the base SHALL fail before anything is published.

#### Scenario: Forgotten bump
- **WHEN** a maintainer pushes the tag `v0.2.0` while the base still references `0.1.0`
- **THEN** the release workflow fails and nothing is published

### Requirement: Validated manifests
Every push and pull request SHALL render every overlay, and the base together with every component, and validate the result against the Kubernetes API schemas.

#### Scenario: Typo in a manifest
- **WHEN** a pull request misspells a field in the Deployment
- **THEN** the CI run fails

#### Scenario: Typo in a component
- **WHEN** a pull request misspells a field in the NetworkPolicy component
- **THEN** the CI run fails

### Requirement: NetworkPolicy component
The repository SHALL provide the kustomize component `deploy/kubernetes/components/network-policy`. It SHALL add a NetworkPolicy that allows ingress to the HomeDDNS pod on its HTTP port only from pods in the namespace `kube-system`, the default for k3s Traefik, and SHALL leave egress unrestricted. Users SHALL be able to change the namespace with a kustomize patch.

#### Scenario: Ingress controller allowed
- **WHEN** an overlay includes the component and Traefik in `kube-system` forwards a request to HomeDDNS
- **THEN** the request reaches the pod

#### Scenario: Other pods blocked
- **WHEN** an overlay includes the component and a pod in another namespace connects to the HomeDDNS pod
- **THEN** the connection is blocked by a cluster that enforces NetworkPolicies
