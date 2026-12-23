# Tasks

## 1. Provider

- [x] 1.1 Create `internal/provider/cloudflare` with an API client on `net/http` (bearer token, error decoding with codes and messages, no token in errors) and register `cloudflare`; blank import in `main.go`
- [x] 1.2 Zones: fixed `CLOUDFLARE_ZONE_ID`, otherwise discovery by hostname and parent domains with a per-hostname cache; tests against a fake API
- [x] 1.3 Records: Get, Upsert (unchanged check, delete-and-create batch, proxy/comment/tags copied, automatic TTL when proxied) and conditional Delete via batch; tests including the replaced-during-delete case and `providertest.RunContract`
- [x] 1.4 Live test behind the `live` build tag and `mise run test:cloudflare` (unused hostname, cleans up)

## 2. Integration and docs

- [ ] 2.1 Add-on: `cloudflare` in `dns_provider`, options `cloudflare_api_token` (password) and `cloudflare_zone_id`, translations
- [ ] 2.2 README: Cloudflare provider setup (token permissions), settings, mention in the intro; update `TestBuildIncludesAllProviders`

## 3. Verification

- [ ] 3.1 Run `mise run fmt:check`, `go vet ./...` (also `-tags live`), `mise run test`, `mise run test:race`, `mise run lint:actions` and `openspec validate add-cloudflare-provider --strict`; verify all pass
