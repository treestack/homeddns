## ADDED Requirements

### Requirement: NetworkPolicy component
The repository SHALL provide the kustomize component `deploy/kubernetes/components/network-policy`. It SHALL add a NetworkPolicy that allows ingress to the HomeDDNS pod on its HTTP port only from pods in the namespace `kube-system`, the default for k3s Traefik, and SHALL leave egress unrestricted. Users SHALL be able to change the namespace with a kustomize patch.

#### Scenario: Ingress controller allowed
- **WHEN** an overlay includes the component and Traefik in `kube-system` forwards a request to HomeDDNS
- **THEN** the request reaches the pod

#### Scenario: Other pods blocked
- **WHEN** an overlay includes the component and a pod in another namespace connects to the HomeDDNS pod
- **THEN** the connection is blocked by a cluster that enforces NetworkPolicies

## MODIFIED Requirements

### Requirement: Validated manifests
Every push and pull request SHALL render every overlay, and the base together with every component, and validate the result against the Kubernetes API schemas.

#### Scenario: Typo in a manifest
- **WHEN** a pull request misspells a field in the Deployment
- **THEN** the CI run fails

#### Scenario: Typo in a component
- **WHEN** a pull request misspells a field in the NetworkPolicy component
- **THEN** the CI run fails
