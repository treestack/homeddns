# HomeDDNS

HomeDDNS lets your routers keep DNS records of your own domain up to date,
like a DynDNS service, but at your DNS provider: netcup (CCP API), AWS
Route53 or Cloudflare.

## Setup

1. Set a **username** and **password**. Routers log in with them. For
   several routers, see [Several routers](#several-routers) below.
2. Choose your **DNS provider** and enter its credentials:
   - **netcup**: customer number, API key and API password from the CCP
     (Stammdaten → API).
   - **AWS Route53**: an access key of an IAM user that may change your
     hosted zone. With **Route53 hosted zone ID** set, the user needs no
     permission to list zones.
   - **Cloudflare**: an API token (My Profile → API Tokens) with the
     permission Zone → DNS → Edit for your zone. With **Cloudflare zone ID**
     set, the token needs nothing else; otherwise add Zone → Zone → Read.
3. Set **Domain** to your zone (e.g. `example.com`) and **Allowed hostnames**
   to the names routers may update (e.g. `home.example.com`). Without an
   allowlist, anyone with the password can change any name in your zones.
4. Start the add-on and check its log.

Routers must reach the add-on on port 8053 (change the host port under
Network). From the internet, forward a port or use a reverse proxy; behind a
proxy, set **Trusted proxies** to its address.

## Several routers

Give every router its own login under **Clients**: a name (the username the
router logs in with), a password and the hostnames it may update, separated
by commas (`*.lab.example.com` allows every name below `lab.example.com`).
A router can then change only its own hostnames, a leaked password exposes
only those, and the log names the router (`user=office`) with every update.

You can keep **Username** and **Password** for one router, limited by
**Allowed hostnames**, or leave both empty and use only **Clients**.

## HTTPS

Turn on **HTTPS** to serve TLS with a certificate from Home Assistant's
`/ssl` folder, for example from the Let's Encrypt add-on. **Certificate
file** and **Private key file** are file names in `/ssl`
(defaults `fullchain.pem` and `privkey.pem`).

## Router setup

Update URL, dyndns2 style:

```
https://<your-host>:8053/nic/update?hostname=home.example.com&myip=<ipaddr>&myipv6=<ip6addr>
```

- **Fritz!Box**: Internet → Permit Access → DynDNS, provider "User-defined",
  update URL `https://<your-host>:8053/nic/update?hostname=<domain>&myip=<ipaddr>&myipv6=<ip6addr>`,
  plus domain, username and password.
- **UniFi**: Dynamic DNS with service `custom`, server
  `<your-host>:8053/nic/update?hostname=%h&myip=%i`.

Without `myip`, the address the router connects from is used. When the
router reaches the add-on inside your home network, that address is private
and gets rejected, so keep `myip` in the URL. More clients (OpenWrt, inadyn,
ddclient): <https://github.com/treestack/homeddns#router-setup>.

## Responses

| Response | Meaning |
|---|---|
| `good <addresses>` | records updated |
| `nochg <addresses>` | records already had these addresses |
| `notfqdn` | hostname missing or invalid |
| `nohost` | hostname not in the allowlist |
| `911` | the DNS provider failed; see the add-on log |

Troubleshooting: <https://github.com/treestack/homeddns#troubleshooting>
