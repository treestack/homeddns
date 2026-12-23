# Security policy

## Supported versions

Only the latest release gets security fixes. Please update before reporting
a problem that might already be fixed.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub: open the repository's
**Security** tab and choose **Report a vulnerability**
(<https://github.com/treestack/homeddns/security/advisories/new>). Do not open
a public issue.

Include what you found, how to reproduce it and which version you used. You
will get an answer within a week. Once a fix is released, the advisory is
published and credits you unless you prefer otherwise.

## Scope

In scope: the `homeddns` binary, the container images, the Home Assistant
add-on and the Kubernetes manifests in this repository. Problems in a DNS
provider's API or in a router's DynDNS client are out of scope, but a hint is
welcome if HomeDDNS could protect against them.
