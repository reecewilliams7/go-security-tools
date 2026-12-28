# client-credentials Specification

## Purpose

Generates OAuth 2.0 client ID and client secret pairs in several formats. Implemented by the public `clientcredentials` package.

## Requirements

### Requirement: Client ID formats
The system SHALL generate client IDs as `uuidv7` (the default), `short-uuid` or `nanoid`.

#### Scenario: UUIDv7
- **WHEN** the type is `uuidv7`
- **THEN** the ID is a version 7 UUID in canonical text form

#### Scenario: Nanoid
- **WHEN** the type is `nanoid`
- **THEN** the ID is 21 characters from the 64-character alphabet `A-Z a-z 0-9 _ -`

### Requirement: Client secret generation
The system SHALL generate client secrets from `crypto/rand`, 32 bytes long and Base64 encoded by default.

#### Scenario: Length limits
- **WHEN** a length below 16 or above 64 bytes is requested
- **THEN** the length is clamped to 16 or 64

#### Scenario: Encodings
- **WHEN** the encoding is `base64`, `base64url` or `hex`
- **THEN** the secret is padded standard Base64, unpadded URL-safe Base64, or lower-case hex

#### Scenario: Unknown encoding
- **WHEN** any other encoding is requested
- **THEN** standard Base64 is used and no error is returned

### Requirement: Failure
The system SHALL return an error and no credentials if either half of the pair cannot be generated.

#### Scenario: ID creation fails
- **WHEN** the client ID creator returns an error
- **THEN** `CreateClientCredentials` returns nil credentials and an error wrapping the original
