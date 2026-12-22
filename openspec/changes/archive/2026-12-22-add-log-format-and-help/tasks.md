# Tasks

## 1. Logging

- [x] 1.1 Add `LOG_FORMAT` (`auto`, `pretty`, `text`, `json`) to `internal/logging`, with colors only on a terminal without `NO_COLOR`; verify with format and escaping tests
- [x] 1.2 Read `LOG_FORMAT` from the same settings as `LOG_LEVEL`, fail on invalid values, and log the options-file messages after the final level and format are set; verify with a test that sets level and format only in the options file
- [x] 1.3 Make standard output the logger's default destination, as the spec requires

## 2. Command line

- [x] 2.1 Add `--help`, `-h`, `help [command]` and `<command> --help` without reading settings; verify with tests for every form
- [x] 2.2 Make `homeddns help --help` show the overview instead of an unknown-command error; verify with a test
- [x] 2.3 Log `starting HomeDDNS` with the version when the server starts
- [x] 2.4 Report the port from `--port` in the configuration summary; verify with a test

## 3. Add-on and docs

- [x] 3.1 Add the `log_format` option with its translation to the add-on
- [x] 3.2 Document `LOG_FORMAT` and help in the README; fix the alignment of the command list

## 4. Verification

- [x] 4.1 Run `mise run fmt:check`, `go vet ./...`, `mise run test`, `mise run test:race`, `openspec validate add-log-format-and-help --strict` and `openspec validate --specs --strict`; verify all pass
