# Spec Delta

## MODIFIED Requirements

### Requirement: Options file problems are not fatal
A missing, unreadable or invalid options file SHALL be logged as a warning and the environment SHALL be used alone. A permission error SHALL add a hint about file permissions. A file is invalid unless it holds exactly one JSON object and nothing else but whitespace.

#### Scenario: Invalid JSON
- **WHEN** `ADDON_OPTIONS_PATH` points to a file with invalid JSON
- **THEN** a warning is logged and settings are read from the environment

#### Scenario: Data after the object
- **WHEN** the options file contains `{"domain":"example.com"} trailing` or two JSON objects in a row
- **THEN** a warning is logged and no option from the file is used
