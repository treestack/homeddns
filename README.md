# HomeDDNS

Self-hosted DynDNS server for your home network. Routers and other dyndns2
clients (inadyn, UniFi, Fritz!Box) update A/AAAA records of a domain you
already own, through that domain's DNS provider.

Inspired by markussiebert's original HomeDDNS.

## Development

All tasks run through [mise](https://mise.jdx.dev/), which also installs the
pinned Go version:

```sh
mise install        # install the toolchain
mise run test       # run all tests
mise run build      # build ./homeddns (static, version "dev")
mise run run        # run the server with settings from the environment
```

Set `VERSION` to stamp a version into the binary: `VERSION=1.0.0 mise run build`.

## License

MIT, see [LICENSE](LICENSE).
