# Router setup

In the examples, `dyndns.example.com:8053` is where your router reaches
HomeDDNS (use `http://` and the LAN address for HomeDDNS in your home
network), `home.example.com` the name to update, and `dyndns` /
`a-long-random-password` the credentials.

## Fritz!Box

Internet → Permit Access → DynDNS, DynDNS provider "User-defined":

- **Update URL:**
  `https://dyndns.example.com:8053/nic/update?hostname=<domain>&myip=<ipaddr>&myipv6=<ip6addr>`
- **Domain name:** `home.example.com`
- **Username / Password:** your credentials

Type the placeholders `<domain>`, `<ipaddr>` and `<ip6addr>` literally; the
Fritz!Box fills them in.

## UniFi

Settings → Internet → your WAN → Dynamic DNS → Create New:

- **Service:** `custom`
- **Hostname:** `home.example.com`
- **Username / Password:** your credentials
- **Server:** `dyndns.example.com:8053/nic/update?hostname=%h&myip=%i`

## OpenWrt

With the `ddns-scripts` package (LuCI: Services → Dynamic DNS), use a custom
update URL:

```
https://[USERNAME]:[PASSWORD]@dyndns.example.com:8053/nic/update?hostname=[DOMAIN]&myip=[IP]
```

with lookup hostname and domain `home.example.com`. Create a second entry
with IPv6 enabled for the AAAA record.

## inadyn

```
custom homeddns {
    username    = dyndns
    password    = a-long-random-password
    ddns-server = dyndns.example.com:8053
    ddns-path   = "/nic/update?hostname=%h&myip=%i"
    hostname    = home.example.com
}
```

## ddclient

```
protocol=dyndns2
use=web
ssl=yes
server=dyndns.example.com:8053
login=dyndns
password='a-long-random-password'
home.example.com
```

## Anything else

Any client that can call a URL with Basic Auth works, see
[Update API](api.md). A cron job on a home machine:

```sh
*/5 * * * * curl -fsS -u dyndns:a-long-random-password "https://dyndns.example.com:8053/nic/update?hostname=home.example.com" >/dev/null
```
