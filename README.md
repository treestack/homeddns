<p align="center">
  <img src="docs/banner.jpg" alt="HomeDDNS – self-hosted dynamic DNS" width="100%">
</p>

<p align="center">
  <a href="https://github.com/treestack/homeddns/actions/workflows/ci.yml"><img src="https://github.com/treestack/homeddns/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/treestack/homeddns/releases/latest"><img src="https://img.shields.io/github/v/release/treestack/homeddns?sort=semver" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/treestack/homeddns" alt="License: MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/treestack/homeddns" alt="Go version"></a>
  <a href="https://homeddns.readthedocs.io/en/latest/installation/#home-assistant-add-on"><img src="https://img.shields.io/badge/Home%20Assistant-add--on-41BDF5?logo=homeassistant&amp;logoColor=white" alt="Home Assistant add-on"></a>
</p>

# HomeDDNS

Self-hosted dynamic DNS for a domain you already own. Your router reports its
public address to HomeDDNS, and HomeDDNS updates the A/AAAA records directly
at your DNS provider (netcup, AWS Route53, Cloudflare), so `home.example.com`
always points to your home network. It runs as a container, a Home Assistant
add-on, on Kubernetes or as a single static binary.

```
router ──dyndns2 update──▶ HomeDDNS ──provider API──▶ DNS record
```

![Status page with three hostnames: one failed update, one up to date, one updated](docs/status.png)

## Documentation

Installation, provider and router setup, all settings, the update API and
troubleshooting are on **[homeddns.readthedocs.io](https://homeddns.readthedocs.io/)**.
The sources are in [`docs/`](docs/); the behaviour is specified in
[`openspec/specs/`](openspec/specs/).

## Development

All tasks run through [mise](https://mise.jdx.dev/), which also installs the
pinned Go version:

```sh
mise install        # install the toolchain
mise run test       # run all tests
mise run test:race  # tests with the race detector
mise run fmt:check  # fail on unformatted files
mise run vuln       # govulncheck
mise run lint:actions    # lint the workflows and their shell scripts (arbitre, shellcheck)
mise run lint:k8s        # render and validate the Kubernetes overlays
mise run release:check   # check the GoReleaser configuration
mise run release:snapshot
                    # build archives and local images in dist/ without publishing
ROUTE53_TEST_HOSTNAME=ddns-test.example.com mise run test:route53
                    # live check against your Route53 zone (unused hostname; cleans up)
CLOUDFLARE_TEST_HOSTNAME=ddns-test.example.com mise run test:cloudflare
                    # the same against your Cloudflare zone (needs CLOUDFLARE_API_TOKEN)
mise run build      # build bin/homeddns (static, version "dev")
mise run run        # run the server with settings from the environment
```

Set `VERSION` to stamp a version into the binary (`VERSION=1.0.0 mise run build`).

To preview the documentation locally (needs Python):

```sh
pip install -r docs/requirements.txt && sphinx-build docs docs/_build/html
```

Changes reach `main` only through pull requests that pass CI. CI runs these
checks for every push to `main`, every pull request and once a week, so newly
published vulnerabilities show up. Dependabot opens weekly
pull requests for GitHub Actions, base images and Go modules. Go and the tools
in `mise.toml` are updated by hand; a failing vulnerability scan in the weekly
run is the reminder for Go.

### Releasing

1. Set the new version in `deploy/kubernetes/base/kustomization.yaml`
   (`newTag`) and `homeddns/config.yaml` (`version`), and move the
   `Unreleased` entries of `CHANGELOG.md` under the new version, in a pull
   request and merge it once CI passes. The release workflow fails if either does not
   match the tag (`TAG=v1.2.3 mise run release:versions` checks it locally).
2. Tag and push: `git tag -a v1.2.3 -m v1.2.3 && git push origin v1.2.3`. A
   suffix such as `v1.2.3-rc.1` makes a pre-release.
3. The release workflow runs the checks again, then GoReleaser publishes the
   GitHub release with the changelog, the archives, SBOMs, checksums and
   signatures, and pushes and signs both images.
4. When a release adds a new image, check that its ghcr.io package is
   public, and make it public in the organisation's package settings if not.

### Adding a provider

1. Create `internal/provider/<name>/` implementing `provider.Provider` and
   calling `provider.Register("<name>", factory)` from `init`. Read settings
   only through the `provider.Settings` passed to the factory.
2. Run `providertest.RunContract` against it in its tests.
3. Add a blank import of the package to `main.go`.

## How this project is built

HomeDDNS is developed with AI coding assistants (Claude), and every line of
code is read and verified by a human before it is merged. Each change starts
as a written specification in `openspec/`, lands through a pull request, and
is merged by the maintainer only after review and a passing CI run: tests,
race detector, `go vet`, vulnerability scan and linters. Provider code is
tested against in-memory fakes of each API; nothing runs against a real DNS
provider without the maintainer's consent. [AGENTS.md](AGENTS.md) holds the
rules the assistants follow.

## License

MIT, see [LICENSE](LICENSE).
