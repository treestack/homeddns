# Tasks

## 1. Dependency updates

- [x] 1.1 Add `.github/dependabot.yml` for GitHub Actions, Docker and Go modules: weekly, grouped, 7-day cooldown
- [x] 1.2 Name the base image in each `FROM` line of `Dockerfile.addon`; verify with `mise run release:snapshot` that both add-on images still build with the right `io.hass.arch`

## 2. Workflows

- [x] 2.1 Replace `actionlint` with `arbitre` and add `shellcheck` in `mise.toml`; verify `mise run lint:actions` passes
- [x] 2.2 Add a weekly schedule to the CI workflow
- [x] 2.3 Add `timeout-minutes` to every job and `cache: false` to the release job's mise step

## 3. Docs and verification

- [x] 3.1 Mention Dependabot and the weekly run in the README's development section
- [x] 3.2 Run `mise run fmt:check`, `mise run test`, `mise run lint:actions`, `mise run lint:k8s`, `mise run release:check` and `openspec validate maintain-dependencies --strict`; verify all pass; after the push, verify CI passes on GitHub
