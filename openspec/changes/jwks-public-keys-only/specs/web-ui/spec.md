# Spec Delta

## ADDED Requirements

### Requirement: JWKS for asymmetric keys only
The web UI SHALL reject a JWKS request for a symmetric key type with an error on the page.

#### Scenario: Symmetric key type
- **WHEN** the JWK form is submitted with JWKS output and `HS256`, `HS384` or `HS512`
- **THEN** the page explains that the key type has no public key, and no keys are generated
