# Proposal

## Why

A JWKS is meant to be published. For `HS256`, `HS384` and `HS512` keys, which have no
public half, all three apps put the secret key in it under a "Public keys" heading. The
CLI also saves it in a file that every user on the machine can read. Separately, the TUI
silently ignores its JWKS option when saving keys to a directory.

## What Changes

- **BREAKING**: `gst jwk create --output-jwks` fails for symmetric key types, before it
  generates or writes anything.
- The web UI shows the same error on the page.
- The TUI shows the JWKS option as unavailable for symmetric key types and ignores it.
- The TUI writes `<output-file>.jwks` when saving keys to a directory, like the CLI.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `jwk-output`: a JWKS holds public keys only, and symmetric key types are rejected.
- `tui`: JWKS option availability, and writing the JWKS file.
- `web-ui`: JWKS requests for symmetric key types are rejected.

## Impact

`internal/jwk`, `cmd/gst/cmd/jwk_create.go`, `cmd/gst-tui/tui`, `internal/web`, and the
CLI reference. Symmetric keys are still available as private JWKs in every app. `.jwks`
files already created from symmetric keys still hold secrets.
