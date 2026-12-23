# home-assistant-addon Specification

## Purpose
Defines the Home Assistant add-on for HomeDDNS: how it is installed, configured and released.

## Requirements

### Requirement: Add-on repository
The repository SHALL be usable as a Home Assistant add-on repository: adding `https://github.com/treestack/homeddns` in the add-on store SHALL list the HomeDDNS add-on with its description, icon and documentation.

#### Scenario: Add the repository
- **WHEN** a user adds `https://github.com/treestack/homeddns` as an add-on repository
- **THEN** the store shows the add-on "HomeDDNS" for amd64 and aarch64 systems, the architectures Home Assistant still supports

### Requirement: Options
The add-on SHALL offer an option for every server setting except the port and the options file path, and the server SHALL read the options as its settings. `dns_provider` SHALL offer `netcup_ccp`, `aws_route53` and `cloudflare`, `dns_ttl` SHALL accept 30 to 86400, and `log_format` SHALL offer `auto`, `pretty`, `text` and `json` with default `auto`.

#### Scenario: Configure Route53
- **WHEN** a user selects `aws_route53`, enters access keys and a zone ID and starts the add-on
- **THEN** the server uses the Route53 provider with those keys and that zone

#### Scenario: Hostname allowlist
- **WHEN** `allowed_hostnames` is `home.example.com`
- **THEN** updates for other hostnames are refused with `nohost`

### Requirement: Secret options hidden
The options for the Basic Auth password, the netcup API key and password, the AWS secret key and the Cloudflare API token SHALL be password fields.

#### Scenario: Options page
- **WHEN** a user opens the add-on configuration
- **THEN** those values are masked

### Requirement: Option descriptions
Every option SHALL have an English name and description in the add-on UI.

#### Scenario: Unclear option
- **WHEN** a user hovers over or expands `cleanup_stale_record`
- **THEN** the UI explains that the other address family's record is deleted after an update

### Requirement: Network
The add-on SHALL publish container port 8053 on host port 8053 by default; the host port SHALL be changeable in the add-on's network settings. It SHALL NOT provide an Ingress panel.

#### Scenario: Different host port
- **WHEN** a user maps the port to 9053 in the network settings
- **THEN** routers reach the server on port 9053

### Requirement: Certificates from Home Assistant
The add-on SHALL mount Home Assistant's `/ssl` share read-only. With `ssl` enabled and the default file names, it SHALL serve HTTPS with `/ssl/fullchain.pem` and `/ssl/privkey.pem`, even when the private key is readable only by root.

#### Scenario: Let's Encrypt add-on certificates
- **WHEN** the Let's Encrypt add-on has written `fullchain.pem` and a root-only `privkey.pem` to `/ssl` and `ssl` is enabled
- **THEN** HomeDDNS serves HTTPS with that certificate

### Requirement: Add-on image
The add-on SHALL use the image `ghcr.io/treestack/homeddns-addon`, which contains the same binary as the release archives, runs as root, and carries the labels `io.hass.type=addon`, `io.hass.version` with the release version and `io.hass.arch` with Home Assistant's name for the image's architecture.

#### Scenario: Same binary
- **WHEN** a user runs `version` in the add-on image of release `v0.2.0`
- **THEN** it prints `0.2.0`

### Requirement: Add-on version follows releases
The add-on version SHALL equal the release version. Releasing a tag that differs from the add-on version SHALL fail before anything is published.

#### Scenario: Update in Home Assistant
- **WHEN** release `v0.2.1` is published with the add-on version `0.2.1`
- **THEN** Home Assistant offers the update and pulls `ghcr.io/treestack/homeddns-addon:0.2.1`

#### Scenario: Forgotten bump
- **WHEN** the tag `v0.2.1` is pushed while the add-on version is still `0.2.0`
- **THEN** the release workflow fails and nothing is published

### Requirement: Add-on lint
Every push and pull request SHALL check the add-on files with the Home Assistant add-on linter.

#### Scenario: Invalid option schema
- **WHEN** a pull request adds an option with an invalid schema type
- **THEN** the CI run fails
