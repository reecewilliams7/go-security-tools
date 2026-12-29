# Design

## Context

`internal/jwk.MarshalJWKS` builds the set for all three apps and falls back to the full
key when there is no public half. Every key in a run has the same type.

## Goals / Non-Goals

**Goals:**
- No app can put secret key material in a JWKS.
- The user is told why, rather than receiving an empty or partial set.

**Non-Goals:**
- Offering a private JWKS.
- Changing the other output for symmetric keys.

## Decisions

- **Enforce it in `MarshalJWKS`.** It returns `ErrNoPublicKey` for any key without a
  public half, so a front end that forgets to check fails safely.
- **Check the key type first in each app.** `internal/jwk.HasPublicKey` lets the CLI fail
  before it writes files, and lets the TUI disable the option.
- **Fail instead of skipping in the CLI.** A script that asks for a JWKS should not
  succeed without one. Restricting the file to `0600` was rejected: the contents would
  still be secrets labelled as public keys.
- **Share `WriteJWKSFile` between the CLI and TUI**, so names and modes cannot differ.

## Risks / Trade-offs

- Scripts that combine HMAC types with `--output-jwks` now fail → the error says why, and
  the private JWK output is unchanged.
