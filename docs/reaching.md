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
