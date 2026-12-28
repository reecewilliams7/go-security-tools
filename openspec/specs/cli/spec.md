# cli Specification

## Purpose

Defines the `gst` command-line interface: its commands, how options are configured, and how it reports errors and its version. Implemented in `cmd/gst`.

## Requirements

### Requirement: Commands
The CLI SHALL provide `jwk create`, `client-credentials create`, `pkce create`, `jwt decode` and `version`.

#### Scenario: Generating several artifacts
- **WHEN** `--count N` is passed to a `create` command
- **THEN** N artifacts are generated, defaulting to 1

#### Scenario: Token from stdin
- **WHEN** `gst jwt decode` runs without `--token`
- **THEN** the token is read from the first line of stdin

#### Scenario: No token
- **WHEN** neither `--token` nor stdin supplies a token
- **THEN** the command fails with `no JWT provided: use --token or pipe via stdin`

### Requirement: Configuration precedence
Every flag SHALL also be settable through an environment variable with the `GST_` prefix, upper-cased, with hyphens replaced by underscores. Flags SHALL take precedence over environment variables, and environment variables over defaults.

#### Scenario: Environment variable
- **WHEN** `GST_COUNT=2` is set and `--count` is not passed
- **THEN** two artifacts are generated

#### Scenario: Flag and environment variable
- **WHEN** `GST_COUNT=2` is set and `--count 1` is passed
- **THEN** one artifact is generated

### Requirement: Errors
On failure the CLI SHALL print the error once to stderr, without usage text, and exit with status 1.

#### Scenario: Unknown key type
- **WHEN** `gst jwk create --kty nope` runs
- **THEN** stderr shows `Error: unknown JWK algorithm: nope` and the exit status is 1

### Requirement: Version
`gst version` SHALL print the version, commit and build date injected at build time.

#### Scenario: Development build
- **WHEN** the binary was built without injected values
- **THEN** it prints `gst version: dev (commit none, built unknown)`

### Requirement: Generated reference
The Markdown reference in `docs/` SHALL be generated from the command definitions.

#### Scenario: A flag changes
- **WHEN** `make docs` runs after a flag is changed
- **THEN** the page for that command reflects the change
