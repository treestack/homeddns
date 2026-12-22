# Design

## Context

The Supervisor starts an add-on from the image named in its `config.yaml`, at the tag equal to the add-on version. It writes the options to `/data/options.json` and can mount `/ssl`; both belong to root, and certificate add-ons usually write private keys with mode 0600. The main image runs as UID 65532. The server already reads `ADDON_OPTIONS_PATH` and maps option keys to setting names by upper-casing them.

## Goals / Non-Goals

**Goals:**
- Install and configure HomeDDNS completely from the Home Assistant UI.
- Same binary in the archives, the main image and the add-on image.
- The main image stays non-root.

**Non-Goals:**
- An Ingress panel or any web UI.
- Building images with the Home Assistant builder or per-architecture image names.
- Translations other than English.

## Decisions

### Same repository, add-on in `homeddns/`
`repository.yaml` lives at the root and the add-on folder is `homeddns/`. The add-on version and the code then change in the same commit. Alternative considered: a separate repository, rejected because the versions would need syncing across repositories.

### Separate add-on image built from the release binary
`Dockerfile.addon` copies the release binary onto the root variant of the distroless static base (pinned by digest), adds the `io.hass.type`, `io.hass.version`, `io.hass.name`, `io.hass.description` and `io.hass.url` labels, and sets `ADDON_OPTIONS_PATH=/data/options.json`. It is a second `dockers_v2` entry in GoReleaser, so it is built, pushed and signed in the same release. Alternative considered: running the main image as root, rejected because it weakens every non-add-on deployment.

The image is one multi-platform image for linux/amd64 and linux/arm64 (`image: ghcr.io/treestack/homeddns-addon` without `{arch}`); the Supervisor pulls the platform that matches the host. Home Assistant dropped armv7, armhf and i386 in 2025.12, so the add-on lists only `amd64` and `aarch64`.

The Supervisor treats images without `io.hass.*` labels as legacy, so the image carries them, including `io.hass.arch` with Home Assistant's architecture names. The Dockerfile has one stage per platform (`amd64`, `arm64`) that only adds the matching label (`amd64`, `aarch64`) to the base, and the final stage starts from the stage for `TARGETARCH`; no `RUN` step is needed. Whether the Supervisor accepts the multi-platform image is checked on a real Home Assistant before the change is archived.

### No port option
The old add-on had a `port` option. Changing it would move the listener inside the container while the Supervisor still maps container port 8053, which breaks the add-on. Users change the host port in the add-on's network settings instead.

### `init: false`
The image has no init system; the server handles signals itself, so the Supervisor's tini is not needed.

### Options as optional fields
Provider-specific options are optional (`str?`, `password?`) so a netcup user is not asked for AWS keys and vice versa. `dns_provider` is a list of the two names. Defaults match the server's defaults.

### Version check in the release workflow
A step before GoReleaser compares the pushed tag without `v` to `version` in `homeddns/config.yaml` (and to the Kubernetes base image tag, see the Kubernetes change). A mismatch fails the run.

### Lint with the Home Assistant add-on linter
CI runs `frenck/action-addon-linter`, pinned to a commit SHA, on `homeddns/`.

## Risks / Trade-offs

- [The add-on image runs as root] → It only contains the static binary; nothing else in it could be abused, and the Supervisor isolates add-ons.
- [Supervisor behaviour with multi-platform images or missing labels] → Verified on a real Home Assistant with a pre-release before archiving; fallback is per-architecture image names with `{arch}`.
- [The first add-on version needs a release] → The add-on starts with the next release; the README says so until then.
