# Spec Delta

## MODIFIED Requirements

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
