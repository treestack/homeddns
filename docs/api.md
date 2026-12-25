# Update API

```sh
# dyndns2 style
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10"
# dual stack
curl -u dyndns:password "https://dyndns.example.com/nic/update?hostname=home.example.com&myip=198.51.0.10&myipv6=2a01:4f8::10"
# path style; without myip the client's address is used
curl -u dyndns:password "https://dyndns.example.com/home.example.com"
```

- `myip` takes an IPv4 or IPv6 address, `myipv6` an IPv6 address. Without
  either, the address the client connects from is used (IPv4 sets A, IPv6
  sets AAAA).
- Private, CGNAT, link-local, loopback, multicast and documentation
  addresses are rejected unless `ALLOW_PRIVATE_IPS=true`.
- Wildcards work: `hostname=*.example.com` (or `/%2A.example.com`).
- `GET /health` answers `OK` without authentication.

## Status page

Open `https://dyndns.example.com/status` in a browser and log in with the
update credentials. It lists every hostname updated since the server
started: its current addresses, whether the last update changed the
records, was already up to date or failed, and when the hostname was last
updated and last changed. The page refreshes every minute.

The history is kept in memory only: after a restart the page is empty until
each router sends its next update. Requests rejected before reaching the
DNS provider (`nohost`, `notfqdn`, a non-public address) do not show up;
look at the log for those.

## Responses

| Response | HTTP | Meaning |
|---|---|---|
| `good <addresses>` | 200 | at least one record changed |
| `nochg <addresses>` | 200 | records already had these addresses |
| `notfqdn` | 200 | hostname missing or invalid |
| `nohost` | 403 | hostname not in `ALLOWED_HOSTNAMES` |
| `911` | 200 | invalid or non-public address, or DNS provider error (then with addresses) |
| — | 401 | missing or wrong credentials |
| — | 429 | 10 failed logins from this client within 15 minutes; `Retry-After: 900` |
| — | 405 | method other than GET |

The path style endpoint answers only the status word, without addresses.
If a dual-stack update changes one record and fails on the other, the
answer is `911` so the client retries; the log names both records.

## Command line

```sh
homeddns                                  # same as "homeddns server"
homeddns server [--port N]                # run the DynDNS server
homeddns update <hostname> [--type A|AAAA] # set a record to this machine's public address
homeddns version                          # print the version
homeddns --list-providers                 # list the providers in this build
homeddns --help                           # show the commands and options
homeddns help update                      # show help for one command (also: update --help)
```

`update` looks up the machine's public IPv4 or IPv6 address at ipify.org,
uses `DOMAIN` as the zone and exits. Errors exit with status 1, command line
mistakes with status 2.
