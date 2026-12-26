# Reaching HomeDDNS

The router must be able to reach HomeDDNS. There are two ways:

**In your home network** (e.g. the Home Assistant add-on, or a container on
a home server): the router calls HomeDDNS at its LAN address, and nothing
needs to be exposed to the internet. HomeDDNS then sees the router's
*private* address, which it rejects, so the router **must send its public
address** in `myip`/`myipv6` (every [router setup](routers.md) does).

**On the internet** (a VPS or a cluster): put HomeDDNS behind a reverse
proxy with HTTPS, or forward a port and turn on HTTPS in HomeDDNS itself
(`SSL=true`, `CERTFILE`, `KEYFILE`). Without `myip`, HomeDDNS uses the
address the router connects from. Behind a proxy, set `TRUSTED_PROXIES` to
the proxy's address so the client address is taken from `X-Forwarded-For`.
Plain HTTP over the internet sends the password readable to everyone on the
way; always use HTTPS there.

## IPv6 and DS-Lite / CGNAT

If your connection has no public IPv4 address, update only the AAAA record.
Send `myipv6` and leave `myip` empty or away; empty values are ignored.
CGNAT addresses (`100.64.0.0/10`) are rejected like private ones. With
`CLEANUP_STALE_RECORD=true`, an update of only one address family deletes the
record of the other one, so an old A record does not keep pointing to an
address you no longer have.

### When the router can't send its IPv6 address

Some routers only put their IPv4 address into the update URL; UniFi's `%i`,
for example, is the IPv4 address. Behind CGNAT that is a
`100.64.0.0/10` address, which HomeDDNS rejects, and the router has no
placeholder for its IPv6 address.

If HomeDDNS runs on the internet, give it a second hostname that has **only
an AAAA record**, for example `dyndns6.example.com` next to
`dyndns.example.com`, and let the router call that name **without** `myip`
or `myipv6`:

```
dyndns6.example.com/nic/update?hostname=%h
```

The router can only reach that name over IPv6, so HomeDDNS sees the
router's IPv6 address as the client address and sets the AAAA record to it.
For this to work:

- the certificate covers the second name, and the reverse proxy accepts
  IPv6 connections for it;
- behind a proxy, `TRUSTED_PROXIES` is set, so HomeDDNS sees the router's
  address and not the proxy's (see below);
- the second name has no A record. Over IPv4 the router would arrive with
  its provider's shared NAT address, which is public, so HomeDDNS would
  accept it and set a useless A record.

Two things to know:

- The record gets the router's own WAN address. A device behind the router
  has its own IPv6 address, so to reach it, either forward from the router
  or let the device update its own record (`curl -6` with the same URL from
  a cron job).
- The router decides when to send an update by watching its IPv4 address.
  If the provider changes your IPv6 prefix while the IPv4 stays the same,
  the AAAA record stays old until the router's next forced update, which
  can be weeks away. If your prefix changes often, add a cron job that calls
  the URL every few minutes.

## Client address behind a proxy

Without `TRUSTED_PROXIES`, the client address is the address of the TCP
connection, and `X-Forwarded-For` is ignored, so nobody can fake an address
with that header. The client address is used when a request has no `myip`, and
for the [failed-login limit](security.md#failed-logins).

`TRUSTED_PROXIES` is a comma-separated list of CIDR prefixes and single
addresses (e.g. `10.42.0.0/16,192.168.1.5`). An invalid entry stops the server
at startup with an error that names it. When the connection comes from a
trusted proxy, HomeDDNS reads the entries of all `X-Forwarded-For` headers
from right to left and takes the first one that is not a trusted proxy as the
client address. Entries may carry a port. If every entry is trusted, the
leftmost one is used. If the client address cannot be read, an update without
`myip` is answered with `911`.

For example, with `TRUSTED_PROXIES=10.0.0.0/8`, a connection from `10.0.0.2`
and `X-Forwarded-For: 203.0.113.5, 198.51.100.10`, the client is
`198.51.100.10`: the address the last proxy added is the one that counts, not
whatever the client claimed.

The server listens on all local addresses, IPv4 and IPv6. With `SSL=true` it
serves HTTPS only; both `CERTFILE` and `KEYFILE` must exist at startup, or the
server stops and names the missing file.
