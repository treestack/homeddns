# Tasks

## 1. Drop single-provider builds

- [ ] 1.1 Import the provider packages directly in `main.go`; delete `provider_netcup.go`, `provider_route53.go`, `providers_test.go` and the four tag-constant test files; add a test that the default build lists both providers; update the `internal/provider` package comment
- [ ] 1.2 Remove the `test:tags` task and `TAGS` from `mise.toml`; update the README development section and "Adding a provider"
- [ ] 1.3 Run `mise run fmt`, `go vet ./...`, `mise run test`, the race tests, `mise run build` with `--list-providers`, and `openspec validate drop-single-provider-builds --strict`; verify all pass and no `single_provider` reference remains outside the archive
