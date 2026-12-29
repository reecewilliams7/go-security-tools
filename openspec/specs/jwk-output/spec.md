# jwk-output Specification

## Purpose

Covers how `gst jwk create` delivers generated keys: printed to the console, written to files, or combined into a JSON Web Key Set. Implemented in `internal/jwk` and `cmd/gst/cmd/jwk_create.go`.

## Requirements

### Requirement: Console output
Without `--output-path`, the CLI SHALL print each key's private and public JWK to stdout as valid JSON, with every JSON value on a single line whatever the terminal width.

#### Scenario: Long RSA values
- **WHEN** an RSA key is printed
- **THEN** members such as `n` and `d` contain no line breaks and the printed JSON parses

#### Scenario: Optional formats
- **WHEN** `--output-base64` or `--output-pem-keys` is set
- **THEN** the Base64 private JWK, or the PEM private and public keys, follow the JWKs

#### Scenario: Symmetric key
- **WHEN** an HMAC key is printed
- **THEN** the public key heading is still printed, with nothing beneath it

### Requirement: File output
With `--output-path`, the CLI SHALL write each key to numbered files in that directory, named after `--output-file` (default `create-jwk`), and print the path of each file instead of its contents.

#### Scenario: File names and modes
- **WHEN** key 1 is written with Base64 and PEM output enabled
- **THEN** `create-jwk-1.jwk`, `create-jwk-base64-1.jwk` and `create-jwk-1.key` are created with mode `0600`
- **AND** `create-jwk-pub-1.jwk` and `create-jwk-1.pub` are created with mode `0644`

#### Scenario: Missing directory
- **WHEN** the output path does not exist
- **THEN** the command fails before generating a key

#### Scenario: Representation not available
- **WHEN** a key has no public JWK or no PEM form
- **THEN** the corresponding files are created empty

### Requirement: JWKS output
With `--output-jwks`, the CLI SHALL combine the public half of every key from the run into one JSON Web Key Set. A JWKS SHALL never contain private or symmetric key material.

#### Scenario: Console
- **WHEN** no output path is set
- **THEN** the set is printed after the keys, under the heading `JWKS (Public Keys):`

#### Scenario: File
- **WHEN** an output path is set
- **THEN** the set is written to `<output-file>.jwks` with mode `0644`

#### Scenario: Symmetric keys
- **WHEN** `--output-jwks` is used with `HS256`, `HS384` or `HS512`
- **THEN** the command fails with an error saying the key type has no public key, and no key is printed or written
