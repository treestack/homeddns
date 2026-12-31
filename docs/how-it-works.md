# How it works

What HomeDDNS does with an update request, in the order it does it. The first
check that fails decides the answer.

1. **Login.** The request needs the Basic Auth credentials
   (`AUTH_USERNAME`, `AUTH_PASSWORD`), otherwise the answer is `401`.
   See [Security](security.md#failed-logins).
2. **Method.** Only `GET` is accepted on the update endpoints (`405`
   otherwise).
3. **Hostname.** It must be present and valid, otherwise `notfqdn`.
4. **Allowlist.** It must match `ALLOWED_HOSTNAMES`, otherwise `nohost`.
5. **Zone.** The zone of the hostname must be determinable, otherwise
   `notfqdn`.
6. **Addresses.** They must be valid and public, otherwise `911`.
7. **Provider.** Only now is the DNS provider called. All calls for one
   request share a time limit of 30 seconds; exceeding it is a provider
   error (`911`).

So a request for a disallowed hostname with a private address answers `nohost`,
not `911`, and never reaches the provider.

## Hostnames

HomeDDNS lower-cases the hostname, decodes a URL-encoded asterisk (`%2A`) and
removes one trailing dot, so `Home.Example.COM.` is `home.example.com`.

A hostname is valid if it

- has at least two labels,
- has labels of 1 to 63 letters, digits and hyphens that do not start or end
  with a hyphen,
- is at most 253 characters long, and
- uses `*` only as the whole first label (`*.example.com`, not
  `a.*.example.com`).

Anything else is answered with `notfqdn`. Underscores are not allowed.

## Zones

HomeDDNS must know which zone a hostname belongs to:

- If `DOMAIN` is set and the hostname equals it or ends with `.` plus it, the
  zone is `DOMAIN`. This is how a delegated subzone works: with
  `DOMAIN=dyn.example.com`, `home.dyn.example.com` is the name `home` in the
  zone `dyn.example.com`.
- Otherwise the zone is the registrable domain according to the
  [Public Suffix List](https://publicsuffix.org/): `home.example.co.uk` is in
  `example.co.uk`. A hostname that is itself a public suffix (`co.uk`) is
  `notfqdn`.
- A hostname equal to its zone (`example.com`) updates the zone apex.

Route53 and Cloudflare can also find the zone themselves, see
[Provider setup](providers.md). `DOMAIN` is stored in lower case without a
trailing dot.

## The allowlist

`ALLOWED_HOSTNAMES` is a comma-separated list. Entries are trimmed and
lower-cased, a trailing dot is removed and empty entries are ignored.

- `home.example.com` allows exactly that name (any capitalisation).
- `*.dyn.example.com` allows every name at any depth below `dyn.example.com`
  (`a.dyn.example.com`, `a.b.dyn.example.com`) and the wildcard record
  `*.dyn.example.com` itself, but **not** `dyn.example.com`. List that name
  separately if routers should update it.

Without `ALLOWED_HOSTNAMES`, every valid hostname is allowed and HomeDDNS logs
a warning at startup.

## Addresses

`myip` takes an IPv4 or IPv6 address, `myipv6` an IPv6 address. Each sets the
record of its family: an IPv4 address sets A, an IPv6 address AAAA. A request
may carry at most one address per family; two IPv6 addresses (for example
`myip=2a01:4f8::10&myipv6=2a01:4f8::20`) or an IPv4 address in `myipv6` are
answered with `911` and change nothing.

- Surrounding whitespace and square brackets (`[2a01:4f8::10]`) are accepted.
- An IPv4-mapped IPv6 address (`::ffff:198.51.0.10`) counts as IPv4.
- Addresses with a zone identifier (`fe80::1%eth0`) and unparsable values are
  rejected.
- Without `myip` and `myipv6`, the client's address is used (see
  [Reaching HomeDDNS](reaching.md#client-address-behind-a-proxy)).

Unless `ALLOW_PRIVATE_IPS=true`, addresses that cannot be public DynDNS
targets are rejected with `911`, a warning in the log and the reason on the
status page: loopback,
unspecified, multicast, link-local, private (RFC 1918, `fc00::/7`), CGNAT
(`100.64.0.0/10`) and the documentation ranges (`192.0.2.0/24`,
`198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32`, `3fff::/20`).

## What gets written

For every address, the record of its family is created or replaced with
`DNS_TTL`. A dual-stack request sets both records. If a record already has the
requested value, nothing is sent to the provider and the answer is `nochg`.

Afterwards the hostname has exactly one record of each family it updated. If
the zone holds several A (or AAAA) records for the hostname, for example from
earlier manual edits, the update keeps one with the new address and removes the
others, and the answer is `good`.

Updates of the same hostname are processed one after another, so a router that
retries while its first request is still running cannot create a second
record. A request that has to wait counts the waiting against its 30-second
limit and is answered with `911` if the limit runs out. Updates of different
hostnames do not wait for each other.

If one record of a dual-stack request is changed and the other fails, the
answer is `911` so the router retries. The changed record is not rolled back;
the log names both records, and the status page shows the changed record's
new address and which record failed.

## Records of the other address family

An update only creates or replaces the records of the address families it
carries. HomeDDNS never deletes another family's record: a request with only an
IPv4 address leaves the AAAA record as it is, and the other way round. If your connection
loses an address family for good, delete its old record by hand at your DNS
provider.
