# Proposal

## Why

Logs are always key-value text, which is hard to read in a terminal and needs parsing in log collectors that understand JSON. The command line has no help: `--help` is a usage error. And in the Home Assistant add-on, debug lines about the options file are lost when `log_level: debug` is set only in the options, because the level from the file is applied after the file has been read.

## What Changes

- New setting `LOG_FORMAT`: `auto` (default; compact readable lines on a terminal, the existing key-value text otherwise), `pretty`, `text` or `json`. An invalid value fails startup. The add-on offers it as option `log_format`.
- Colors only on a terminal, and never when `NO_COLOR` is set.
- Options-file messages are logged after the final level and format are chosen, so `log_level: debug` in the options shows them.
- An info line `starting HomeDDNS` with the version when the server starts.
- Help: `homeddns --help`, `-h`, `homeddns help [command]` and `<command> --help` print usage, options and examples and exit 0, without reading any setting.
- The configuration summary shows the port the server actually uses, including `--port`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `logging`: "Output" allows the new formats; new requirements "Log format", "Colors" and "Startup line"; "Log level from all sources" also covers the options-file messages.
- `cli`: new requirement "Help".
- `configuration`: "Setting names and defaults" adds `LOG_FORMAT`; "Configuration summary" reports the effective port.
- `home-assistant-addon`: "Options" names the log format option.

## Impact

- Code: `internal/logging`, `internal/config`, `main.go`, with tests; add-on `config.yaml` and translations; README.
- Default output for containers, the add-on and redirected logs is unchanged (key-value text).
