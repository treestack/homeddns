# Spec Delta

## MODIFIED Requirements

### Requirement: Options
The add-on SHALL offer an option for every server setting except the port and the options file path, and the server SHALL read the options as its settings. `dns_provider` SHALL offer `netcup_ccp` and `aws_route53`, `dns_ttl` SHALL accept 30 to 86400, and `log_format` SHALL offer `auto`, `pretty`, `text` and `json` with default `auto`.

#### Scenario: Configure Route53
- **WHEN** a user selects `aws_route53`, enters access keys and a zone ID and starts the add-on
- **THEN** the server uses the Route53 provider with those keys and that zone

#### Scenario: Hostname allowlist
- **WHEN** `allowed_hostnames` is `home.example.com`
- **THEN** updates for other hostnames are refused with `nohost`
