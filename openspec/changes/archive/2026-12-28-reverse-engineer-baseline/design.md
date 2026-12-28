# Design

## Context

The code is small and already split by artifact type, with three front ends over the
same packages.

## Goals / Non-Goals

**Goals:**
- One capability per cohesive area of behaviour.
- Every requirement reflects real code, with concrete values that can be tested.

**Non-Goals:**
- No fixes or refactors. Behaviour that is odd but real is recorded as it is.

## Decisions

- **Shared packages and front ends get separate specs.** A key type is specified once
  in `jwk-generation`; `cli`, `tui` and `web-ui` cover only their own surface.
- **Odd behaviour is written as scenarios**, so changing it needs a deliberate delta.
  Known cases:
  - A JWKS of symmetric keys contains the secret keys, and its file mode is `0644`.
  - Symmetric keys still produce an empty public-key section and empty files.
  - Out-of-range counts are clamped in the TUI but reset to 1 in the web UI.
  - An unknown `--secret-encoding` falls back to Base64 without an error.
  - The TUI ignores its JWKS option when writing to files.
  - The TUI results screen breaks long values at the terminal width.

## Risks / Trade-offs

- Specs drift if they are not maintained → behaviour changes go through an OpenSpec
  change, and AGENTS.md says so.
