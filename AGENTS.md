# AGENTS.md — go-security-tools

`go-security-tools` generates and inspects OAuth 2.0 / OpenID Connect artifacts:
JSON Web Keys, client credentials, PKCE pairs and decoded JWTs. It ships three
apps (`gst` CLI, `gst-tui` terminal UI, `gst-web` web UI) over importable Go
packages.

`github.com/reecewilliams7/go-security-tools` · Go version: the `go` directive in `go.mod`

## Layout

```
cmd/
  gst/                 CLI entry point; cmd/ holds the cobra commands, di.go the wiring
  gst-tui/             terminal UI entry point; tui/ holds the Bubble Tea models
  gst-web/             web server entry point: slog, timeouts, graceful shutdown
  create-docs/         generates docs/gst*.md from the cobra commands
clientcredentials/     public: client ID and client secret creators
jwk/                   public: RSA, ECDSA, OKP and HMAC key creators
pkce/                  public: S256 verifier/challenge creator
internal/
  jwk/                 JWKOutput, console/file writers, MarshalJWKS
  jwt/                 JWT decoding (no signature verification)
  web/                 web handlers and embedded HTML templates
docs/                  gst*.md is generated from the commands; run `make docs`
openspec/              behaviour specs (specs/) and proposed changes (changes/)
plan/REQUIREMENTS.md   the original requirements, superseded by openspec/specs/
```

## Build, run, test

```bash
make build        # bin/gst, bin/gst-tui, bin/gst-web, with version info
make test         # go test ./... -race -cover
make lint         # golangci-lint v2 (make lint-install installs the pinned version)
make fmt vet
make docs         # after changing any command or flag
make run-tui
make run-web      # http://localhost:8080
```

CI runs the same steps, so a red build can be reproduced locally.

## Configuration

CLI flags take precedence over `GST_*` environment variables, which take
precedence over defaults. Hyphens become underscores: `--output-base64` is
`GST_OUTPUT_BASE64`. A new flag needs a constant in `cmd/gst/cmd/constants.go`,
a flag definition, and a `viper.BindPFlag` call in the command's `PreRunE`;
without the binding the flag is silently ignored.

## Architecture

- Public packages expose a small `Create()` interface with one implementation
  per algorithm. The apps choose an implementation and never generate key
  material themselves.
- `package main` only wires things together. Nothing under `internal/` imports `cmd/`.
- Adding an algorithm or ID type means wiring it in **three** places:
  `cmd/gst/cmd/di.go`, `cmd/gst-tui/tui/*_form.go` and `internal/web/handlers.go`.

## Key libraries

- **spf13/cobra, spf13/viper** — CLI commands and configuration.
- **lestrrat-go/jwx/v2** — JWK encoding, key IDs and PEM.
- **google/uuid, lithammer/shortuuid** — client IDs.
- **charmbracelet/bubbletea, bubbles, lipgloss** — terminal UI.

## Conventions

- Randomness comes from `crypto/rand`. Never log key material or secrets.
- Private key files are created with mode `0600`.
- Wrap errors with `%w` and a lower-case description of what was being done.
  Only `main` decides to exit.
- `gst-web` logs with an injected `*slog.Logger`; there are no global loggers.
- Import groups: stdlib, third-party, then this module.
- Tests sit beside the code, table-driven where it helps. `make test` and
  `make lint` must pass before a change is done.
- File names: interface in `<concept>.go`, implementation in
  `<implementation>_<concept>.go`.

## Specs

Behaviour is specified in `openspec/specs/<capability>/spec.md`. Propose
behaviour changes with the `openspec-propose` skill, and archive a change once
it has merged.

## Releases

Push a tag from `main`: `git tag v1.4.0 && git push origin v1.4.0`. The release
workflow refuses stable tags that are not on `main`, then GoReleaser publishes
the archives and `checksums.txt`. A suffixed tag such as `v1.5.0-rc.1` can come
from any branch and becomes a GitHub pre-release.

The `Version`, `Commit` and `Date` variables in each `cmd/*/main.go` are set
through `-ldflags`. Their names are case-sensitive and must match the `Makefile`
and `.goreleaser.yaml`.
