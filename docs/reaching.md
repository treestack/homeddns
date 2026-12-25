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
