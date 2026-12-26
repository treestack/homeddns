# HomeDDNS

Self-hosted dynamic DNS for a domain you already own. Your router reports its
public address to HomeDDNS, and HomeDDNS updates the A/AAAA records directly
at your DNS provider, so `home.example.com` always points to your home
network. No third-party DynDNS account is needed.

Supported DNS providers: **netcup** (CCP API), **AWS Route53** and **Cloudflare**.

```
router ──dyndns2 update──▶ HomeDDNS ──provider API──▶ DNS record
         (Basic Auth)                 (netcup / Route53 / Cloudflare)
```

HomeDDNS speaks the dyndns2 protocol that most routers and update clients
support (Fritz!Box, UniFi, OpenWrt, inadyn, ddclient). It runs as a container,
a Home Assistant add-on, on Kubernetes or as a single static binary.

## Quick start

1. Get API credentials from your DNS provider (see
   [Provider setup](providers.md)).
2. Start HomeDDNS, here with Docker and Route53:

    ```sh
    docker run -d --name homeddns --restart unless-stopped -p 8053:8053 \
      -e AUTH_USERNAME=dyndns -e AUTH_PASSWORD='a-long-random-password' \
      -e DOMAIN=example.com -e ALLOWED_HOSTNAMES=home.example.com \
      -e DNS_PROVIDER=aws_route53 \
      -e AWS_ACCESS_KEY_ID=AKIA… -e AWS_SECRET_ACCESS_KEY=… \
      ghcr.io/treestack/homeddns:latest
    ```

3. Send a test update with your public IPv4 address (`curl -4
   https://api.ipify.org` shows it):

    ```sh
    curl -u dyndns:a-long-random-password \
      "http://localhost:8053/nic/update?hostname=home.example.com&myip=<your public IPv4>"
    ```

    The answer `good <address>` means the record was written; the same
    request again answers `nochg <address>`. A private, CGNAT or
    documentation address is rejected with `911`.
4. Check the record: `dig +short home.example.com`.
5. [Configure your router](routers.md) to send updates from now on.

## Where to go next

- [Installation](installation.md): container, Home Assistant add-on,
  Kubernetes, binary. The [add-on](addon.md) has its own page.
- [Provider setup](providers.md): netcup, AWS Route53, Cloudflare.
- [How it works](how-it-works.md): hostnames, zones, the allowlist, addresses.
- [Reaching HomeDDNS](reaching.md): LAN or internet, proxies, IPv6 and CGNAT.
- [Router setup](routers.md): Fritz!Box, UniFi, OpenWrt, inadyn, ddclient.
- [Update API](api.md): requests, responses, status page, command line.
- [Settings](settings.md): every setting and the log format.
- [Secrets](secrets.md): passwords and keys from files, Docker and Kubernetes
  secrets, OpenBao and Vault Agent.
- [Security](security.md) and [Troubleshooting](troubleshooting.md).

HomeDDNS is open source (MIT) on
[GitHub](https://github.com/treestack/homeddns). Inspired by markussiebert's
original HomeDDNS.

```{toctree}
:hidden:

installation
addon
providers
how-it-works
reaching
routers
api
settings
secrets
security
troubleshooting
```
