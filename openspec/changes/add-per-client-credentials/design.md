# Design

## Context

Today `internal/auth` compares one username and password in constant time, and `internal/update` checks the hostname against one global allowlist. Routers authenticate with HTTP Basic, so a "client" is a username/password pair; each one now gets its own allowlist.

## Decisions

**Clients file in TOML.** One table per client:

```toml
[clients.home]
password_hash = "$2a$12$…"
hostnames = ["home.example.com"]
```

TOML over YAML: it is meant for configuration, has no implicit type conversion (YAML turns `no` into `false`) and no significant indentation. TOML itself rejects duplicate client names. Decoding is strict: unknown keys fail startup, so a typo like `hostname` is not silently ignored. Syntax errors name the file and line, other errors the client. `password_hash` must be bcrypt (`$2a$`, `$2b$` or `$2y$`), so the file cannot hold plain passwords by mistake. Hostnames follow the existing allowlist rules; an empty list is an error (a file client can never mean "all names"). Library: `github.com/BurntSushi/toml`, small and without dependencies.

**bcrypt, not argon2id.** Both are secure for this use. argon2id's recommended settings need about 19 MiB per check, which a few concurrent wrong logins turn into an out-of-memory kill in a 64 MiB pod. bcrypt needs almost no memory and is available in common tools (`htpasswd -nbB`). `homeddns hash-password` uses cost 12.

**Implicit client stays plain text.** `AUTH_USERNAME`/`AUTH_PASSWORD`/`ALLOWED_HOSTNAMES` keep their exact current meaning, including "no allowlist means all hostnames" with the startup warning. The existing promise that `AUTH_PASSWORD` is never interpreted as a hash stays.

**Add-on clients use plain passwords.** The Home Assistant UI cannot hash; its options file is readable by root only, the same protection as today's `auth_password`. The add-on's `auth_username` loses its default `dyndns`, otherwise a clients-only setup would have a username without password and fail at startup; existing installations keep their saved value. The `clients` option is never logged, not even at debug level.

**Log key `user`.** Update lines name the client as `user=<name>`; `client=` stays the address in the login warnings, as before.

**Lookup and timing.** The username selects the client. As soon as any client has a bcrypt hash, every login runs exactly one bcrypt check: the client's own hash, or for unknown usernames and plain-text clients a dummy hash of a random value. The dummy uses the highest cost among the configured hashes, so all paths take about as long and the response time reveals neither whether a username exists nor which kind of client it is. Without hashed clients nothing changes: the constant-time comparison of today, no bcrypt.

**CPU limit for hash checks.** Each bcrypt check costs tens of milliseconds of CPU. At most 4 run at once; further requests wait up to 10 seconds for a slot and then get 401 without counting as a failed login. Together with the per-address lockout this keeps password guessing from monopolising the CPU.

**Client in the request context.** The auth middleware stores the authenticated client; the update service reads its allowlist and name from there. The core keeps one code path; the single-client setup is a client named after `AUTH_USERNAME`.

## Risks

- A wrong hash cost in the file (e.g. 4) makes guessing cheaper; `hash-password` and the docs use 12, and the startup log warns about costs below 10.
- Combining both sources can surprise: the docs state that `ALLOWED_HOSTNAMES` applies only to the `AUTH_USERNAME` client.
