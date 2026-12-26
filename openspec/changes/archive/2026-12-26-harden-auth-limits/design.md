# Design

## Context

`auth.Limiter` keeps a `map[netip.Addr]*failures`. Once the map holds more than 1024 entries (`pruneAbove`), `Fail` scans every entry for expired ones, under one mutex shared with `Blocked` and `Reset`. Within a window nothing expires, so a flood keeps the map growing and makes every scan longer. The limiter sees the address that `clientip.Resolver` returns, and that address is already unmapped (IPv4-mapped IPv6 becomes IPv4).

`auth.Middleware` honours `Config.UserHeader` whenever the peer is trusted. It does not check the path itself, because the server registers it only for `/status`. Go's `ServeMux` unescapes each path segment before matching, so `/%73tatus` and `/%73%74atus` reach that handler too. I checked this with Go 1.27.

## Goals / Non-Goals

**Goals:**
- A client that controls a /64 gets the same 10 guesses per window as an IPv4 client.
- The work done per failed login stays bounded no matter how many clients fail.
- The proxy user header is honoured only on the exact path a proxy rule matches.

**Non-Goals:**
- Aggregating IPv4 clients (per /24) or IPv6 clients at a coarser level than /64 (/56, /48). A larger address space still gives more guesses; see Risks.
- Persisting limiter state or sharing it between replicas.
- Making `/status` reject non-literal paths. With Basic credentials they keep working.

## Decisions

### Limiter key: `netip.Prefix`

The map key becomes a `netip.Prefix`: `/32` for IPv4 and the masked `/64` for IPv6. A small helper `limitKey(addr)` builds it. The zero (unresolvable) address keeps its own shared bucket, as before.
- *Alternative:* keep `netip.Addr` and mask IPv6 addresses to `::/64` form. This also works, but a `Prefix` key says in the type what is counted.

### Cap: evict the oldest window

There is a hard cap of `maxEntries = 4096`. A failure from a new client when the map is full first prunes expired entries (if the minute has passed), then evicts the entry with the earliest `start`. Evicting means one O(n) scan over at most 4096 entries, and it only happens while the map is full. That cost is fixed and does not grow.
- *Alternative: one shared overflow bucket for new clients when full.* Rejected. The bucket fills within seconds, and `Blocked` would then answer 429 to every legitimate router that is not tracked yet. That hands the attacker a denial of service.
- *Alternative: refuse to track new clients when full.* Rejected. A flood would make every later client unlimited.
- Evicting lets an attacker with more than 4096 /64s push its own blocked entries out. But each fresh /64 already gives it 10 new guesses, so eviction gives it nothing extra. 4096 entries use well under 1 MB.

### Pruning: at most once per minute

`Limiter` gets a `lastPrune time.Time`. `Fail` prunes when `now - lastPrune >= time.Minute`, whatever the map size. `pruneAbove` is removed. Expired entries also leave lazily in `Blocked`, as today.

### Literal path for the user header

`auth.Config` gets `UserHeaderPath string`. The header is honoured only when `r.URL.EscapedPath() == config.UserHeaderPath`. The server sets it to `/status`. For a percent-encoded request, `EscapedPath()` returns the original spelling (`/%73tatus`), so the comparison fails and the request falls through to Basic Auth.
- *Alternative: check `r.URL.RawPath == ""`.* Rejected. It is less explicit and also accepts paths that happen to be in Go's default encoding.
- *Alternative: answer 400 for any non-canonical path at the server level.* Rejected. It is broader than needed and could break routers that send odd encodings to the update endpoints.
- If `UserHeaderPath` is empty, the header is never honoured. A misconfigured caller then fails closed.

### Docs: remove the header on the router route

Both Traefik examples get a `headers` middleware on the catch-all route that sets the user header to an empty value: `customRequestHeaders: {X-Auth-Request-User: ""}` and the matching one for `Remote-User`. Traefik deletes a header that is set to an empty value. This protects deployments that run an older HomeDDNS, and any proxy whose path matching differs from Go's.

## Risks / Trade-offs

- [IPv6 users who share a /64 share a counter] → In practice that is one household. A neighbour's failures can only block the same network, and a successful login resets the counter for the whole /64.
- [Providers that hand out /48 or /56 per customer give 256 to 65536 /64s] → That is still 2,560 or more guesses per 15 minutes, far too few against a reasonably strong password. The docs already recommend a long random password. Coarser aggregation stays out of scope.
- [Proxies that normalise `/%73tatus` to `/status` before forwarding] → HomeDDNS then sees the literal path, and the proxy's own route applied its login. The change is only stricter, never looser.
