# Proposal

## Why

Many HomeDDNS users run Home Assistant on the same box as their router integration. An add-on lets them install and configure HomeDDNS from the Home Assistant UI, with certificates from the Home Assistant `/ssl` share, instead of running a container by hand.

## What Changes

- This repository becomes a Home Assistant add-on repository: `repository.yaml` at the root and the add-on in `homeddns/` (manifest, English translations, add-on docs, store README, icon and logo).
- The add-on options cover every server setting except the port, including the settings the old add-on lacked (`allowed_hostnames`, `trusted_proxies`, `allow_private_ips`, `cleanup_stale_record`, `route53_zone_id`). Secrets use password fields.
- A second image, `ghcr.io/treestack/homeddns-addon`, built by GoReleaser from the same release binary. It runs as root so it can read the root-owned files the Supervisor provides, and carries the `io.hass.*` labels. The main image stays non-root.
- No Ingress panel: HomeDDNS has no web UI.
- The add-on version must equal the release tag; the release workflow checks it. The first add-on release is the next version after `v0.1.0`.
- CI lints the add-on with the Home Assistant add-on linter.

## Capabilities

### New Capabilities
- `home-assistant-addon`: the add-on repository, the add-on's options and how they map to settings, its image and how it tracks releases.

### Modified Capabilities
- `release-artifacts`: a release also publishes and signs the add-on image.

## Impact

- New files: `repository.yaml`, `homeddns/` (config, translations, docs, images), `Dockerfile.addon`.
- `.goreleaser.yaml`: a second image entry; the signing configuration already covers all images.
- CI: add-on lint step; release workflow: version check.
- README: installing the add-on.
- No change to the program.
