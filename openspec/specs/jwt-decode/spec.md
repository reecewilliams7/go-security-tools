# jwt-decode Specification

## Purpose

Decodes a JWT so that its header, claims and expiry can be inspected. It never verifies the signature. Implemented by `internal/jwt`.

## Requirements

### Requirement: Decode without verification
The system SHALL decode the header and payload of a three-part JWT, ignoring surrounding whitespace, and SHALL NOT verify or decode the signature.

#### Scenario: Valid token
- **WHEN** a well-formed JWT is decoded
- **THEN** its header and payload are returned as JSON objects

#### Scenario: Wrong number of parts
- **WHEN** the token does not have exactly three dot-separated parts
- **THEN** the error is `invalid JWT: expected 3 dot-separated parts`

#### Scenario: Malformed part
- **WHEN** the header or payload is not unpadded Base64url, or does not contain a JSON object
- **THEN** an error names the part that failed

### Requirement: Expiry
The system SHALL report the `exp` claim as a UTC time and whether that time has passed.

#### Scenario: Expired token
- **WHEN** `exp` is in the past
- **THEN** the token is reported as expired

#### Scenario: No usable expiry
- **WHEN** `exp` is missing or is not a number
- **THEN** no expiry time is reported and the token is not treated as expired
