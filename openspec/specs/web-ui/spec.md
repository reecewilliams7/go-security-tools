# web-ui Specification

## Purpose

Defines `gst-web`, a server-rendered web UI for the same tools, and how its server starts and stops. Implemented in `internal/web` and `cmd/gst-web`.

## Requirements

### Requirement: Pages
The web UI SHALL serve `/`, `/jwk`, `/client-credentials`, `/pkce` and `/jwt`. Each tool page SHALL show its form on GET, and the form with its results on POST.

#### Scenario: Unknown path
- **WHEN** any other path is requested
- **THEN** the response is 404

#### Scenario: Copying a result
- **WHEN** the user clicks Copy on a result
- **THEN** the exact text of that result is placed on the clipboard

### Requirement: Form validation
The web UI SHALL reject unknown key, client ID and secret types with an error on the page, and SHALL replace out-of-range numbers with defaults.

#### Scenario: Unknown key type
- **WHEN** the submitted key type is not supported
- **THEN** the page shows `invalid key type` and no keys are generated

#### Scenario: Count out of range
- **WHEN** the count is not a number, or is outside 1–10 for JWKs or 1–20 for credentials and PKCE pairs
- **THEN** one artifact is generated

#### Scenario: Secret settings out of range
- **WHEN** the secret length is outside 16–64 or the encoding is unknown
- **THEN** 32 bytes or `base64` is used

### Requirement: Render failures
The web UI SHALL answer a failed render with a plain 500 response and log the cause without exposing it.

#### Scenario: Template error
- **WHEN** a page fails to render
- **THEN** no partial page is sent and the body is `internal server error`

### Requirement: Server lifecycle
`gst-web` SHALL listen on port 8080 on all interfaces, log to stderr with `log/slog`, and shut down gracefully on SIGINT or SIGTERM.

#### Scenario: Shutdown
- **WHEN** the process receives SIGTERM
- **THEN** it stops accepting connections, waits up to 10 seconds for requests in progress, and exits with status 0

#### Scenario: Port in use
- **WHEN** port 8080 is not available
- **THEN** the error is logged and the exit status is 1

### Requirement: JWKS for asymmetric keys only
The web UI SHALL reject a JWKS request for a symmetric key type with an error on the page.

#### Scenario: Symmetric key type
- **WHEN** the JWK form is submitted with JWKS output and `HS256`, `HS384` or `HS512`
- **THEN** the page explains that the key type has no public key, and no keys are generated
