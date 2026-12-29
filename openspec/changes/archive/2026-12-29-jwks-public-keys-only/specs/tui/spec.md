# Spec Delta

## MODIFIED Requirements

### Requirement: JWK options
The JWK form SHALL offer every supported key type, toggles for Base64, PEM and JWKS output, and an optional output directory and file name.

#### Scenario: Output directory set
- **WHEN** an output directory is given
- **THEN** keys, and the JWKS if it is on, are written with the same names and modes as the CLI, and the results screen lists the paths

#### Scenario: Symmetric key type
- **WHEN** `HS256`, `HS384` or `HS512` is selected
- **THEN** the JWKS option is shown as unavailable and no JWKS is produced, even if it was turned on earlier
