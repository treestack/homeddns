# Proposal

## Why

HomeDDNS has one login for every client, and every client may update every allowed hostname. When one router's password leaks, all hostnames are exposed; a single device cannot be locked out without reconfiguring all of them; and the log does not say which device sent an update.

## What Changes

- **Clients:** several named clients, each with its own password and its own hostnames (exact names and `*.suffix` patterns). A client updating a name that is not its own gets `nohost`.
- **Clients file:** `CLIENTS_FILE` points to a TOML file with one table per client (`[clients.<name>]` with `password_hash` and `hostnames`). Passwords in the file are always bcrypt hashes. New command `homeddns hash-password` creates them; the hash part of `htpasswd -nbB` output works too.
- **Unchanged simple setup:** `AUTH_USERNAME`, `AUTH_PASSWORD` (plain text, as now) and `ALLOWED_HOSTNAMES` keep working and form one implicit client. Both ways can be combined; client names must be unique.
- **Home Assistant:** a `clients` list option (name, password, hostnames); the add-on hashes nothing, its options file is root-only like today. `auth_username` and `auth_password` become optional when clients are configured.
- **Logs:** every update line names the client.
- **Required credentials:** the server needs at least one client from any source.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `authentication`: credentials are checked against all clients; bcrypt hashes for file clients; limited concurrent hash checks.
- `hostname-policy`: the allowlist belongs to the authenticated client.
- `configuration`: `CLIENTS_FILE`, the add-on's `clients` list, and the changed required-credentials rule.
- `cli`: `hash-password` command.
- `logging`: update lines name the client.
- `home-assistant-addon`: the `clients` option.

## Impact

- New dependencies `golang.org/x/crypto` (bcrypt) and `github.com/BurntSushi/toml` (no dependencies of its own).
- Code: `internal/auth`, `internal/config`, `internal/update` (allowlist per client, client in logs), `internal/server`, `main.go`; add-on `config.yaml` and translations; README.
- No change for existing setups: without `CLIENTS_FILE` and `clients`, behaviour is identical.
