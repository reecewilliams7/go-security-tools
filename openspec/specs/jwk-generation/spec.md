# jwk-generation Specification

## Purpose

Generates JSON Web Keys for asymmetric and symmetric algorithms, and derives the representations the apps display. Implemented by the public `jwk` package and `internal/jwk.JWKOutput`.

## Requirements

### Requirement: Supported key types
The system SHALL generate keys of these types: `RSA-2048`, `RSA-4096`, `ECDSA-P256`, `ECDSA-P384`, `ECDSA-P521`, `OKP-Ed25519`, `OKP-X25519`, `HS256`, `HS384` and `HS512`.

#### Scenario: HMAC key sizes
- **WHEN** an `HS256`, `HS384` or `HS512` key is generated
- **THEN** it is an `oct` key holding 32, 48 or 64 random bytes respectively

#### Scenario: Unsupported curve or algorithm in the library
- **WHEN** an OKP creator is given an unknown curve, or an HMAC creator an unknown algorithm
- **THEN** `Create` returns an error naming the unsupported value

#### Scenario: Unknown ECDSA curve in the library
- **WHEN** `NewECDSAJWKCreator` is given a curve other than `P256`, `P384` or `P521`
- **THEN** `Create` generates a P-256 key

### Requirement: Cryptographic randomness
All key material SHALL come from Go's `crypto/rand`.

#### Scenario: Generating any key
- **WHEN** a key of any supported type is generated
- **THEN** its random input is read from `crypto/rand.Reader`

### Requirement: Key ID
Every generated key SHALL carry a `kid` derived from its JWK thumbprint.

#### Scenario: Several keys
- **WHEN** several keys are generated in one run
- **THEN** each has its own `kid`, and the public JWK has the same `kid` as its private JWK

### Requirement: Derived representations
For each key the system SHALL provide the private JWK as JSON indented by two spaces and the compact private JWK encoded as standard Base64. Asymmetric keys SHALL also provide a public JWK and, where the library supports it, PEM-encoded private and public keys.

#### Scenario: Asymmetric key
- **WHEN** an RSA, ECDSA or Ed25519 key is generated
- **THEN** the public JWK contains no private members and both PEM strings are present

#### Scenario: X25519 key
- **WHEN** an `OKP-X25519` key is generated
- **THEN** the private and public JWKs are present and the PEM strings are empty

#### Scenario: Symmetric key
- **WHEN** an HMAC key is generated
- **THEN** the public JWK and both PEM strings are empty
