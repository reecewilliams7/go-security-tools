# Proposal

## Why

The repository has no behaviour specs. `plan/REQUIREMENTS.md` predates the OKP and
HMAC keys, PKCE, JWT decoding, the terminal UI and the web UI, so there is nothing
current to diff a change against.

## What Changes

- No code changes.
- Document the current behaviour of all three apps and the shared packages, checked
  against the source.

## Capabilities

### New Capabilities

- `jwk-generation`: key types, key IDs and the representations derived from a key.
- `jwk-output`: how the CLI prints keys, writes them to files and builds a JWKS.
- `client-credentials`: client ID formats and client secret generation.
- `pkce`: S256 verifier and challenge generation.
- `jwt-decode`: decoding a JWT and reporting its expiry.
- `cli`: command tree, configuration precedence, errors and version output.
- `tui`: terminal UI navigation, forms and results screen.
- `web-ui`: web pages, form validation and server lifecycle.
- `release-pipeline`: CI checks and tag-driven releases.

### Modified Capabilities

None.

## Impact

Documentation only. `plan/REQUIREMENTS.md` is superseded but kept for history.
