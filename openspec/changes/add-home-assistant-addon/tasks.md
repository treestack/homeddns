# Tasks

## 1. Add-on files

- [x] 1.1 Add `repository.yaml` and `homeddns/config.yaml` (name, slug, version, arch, image, `init: false`, port 8053, `/ssl` read-only, options and schema as in the spec, no Ingress, no port option); verify with the add-on linter locally (container) and that every schema key maps to a setting the server reads
- [x] 1.2 Add `homeddns/translations/en.yaml`, `homeddns/DOCS.md`, `homeddns/README.md`, `icon.png` and `logo.png`; verify every option has a translation and the docs match the options

## 2. Add-on image

- [x] 2.1 Add `Dockerfile.addon` and a second `dockers_v2` entry; verify with a snapshot that the add-on images build for all three platforms, run as root, carry the `io.hass.*` labels, and that the local-architecture image started with a sample `/data/options.json` and a root-only key in `/ssl` serves HTTPS and answers `/health`

## 3. CI and release

- [ ] 3.1 Add the add-on linter to CI and the version check (add-on version and Kubernetes base tag against the pushed tag) to the release workflow; verify with actionlint and by running the check script locally with matching and mismatching versions
- [ ] 3.2 README: installing the add-on, and the version bump in the release steps; verify names match

## 4. Live verification (each step only with the user's OK)

- [ ] 4.1 Release a pre-release (e.g. `v0.2.0-rc.1`, add-on version set accordingly); verify both images are signed, and ask the user to install the add-on on their Home Assistant and confirm it starts, reads its options and answers an update
