# pkce Specification

## Purpose

Generates PKCE code verifier and code challenge pairs as defined by RFC 7636. Implemented by the public `pkce` package.

## Requirements

### Requirement: S256 pairs
The system SHALL generate a code verifier from 64 `crypto/rand` bytes encoded as unpadded Base64url, and a code challenge that is the unpadded Base64url SHA-256 digest of the verifier.

#### Scenario: Generated pair
- **WHEN** a pair is generated
- **THEN** the verifier is 86 characters, the challenge is 43 characters, and the method is `S256`
