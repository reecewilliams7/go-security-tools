# tui Specification

## Purpose

Defines `gst-tui`, the interactive terminal UI: how users move between screens, fill in forms and read results. Implemented in `cmd/gst-tui/tui`.

## Requirements

### Requirement: Menu
The TUI SHALL start in the alternate screen on a menu offering Create JWK, Create Client Credentials, Create PKCE, Decode JWT and Quit, with the version next to the title.

#### Scenario: Choosing an item
- **WHEN** the user moves with the arrow keys or `j`/`k` and presses enter or space
- **THEN** the selected form opens, or the program quits

#### Scenario: Quitting
- **WHEN** the user presses `q` on the menu, or ctrl+c on any screen
- **THEN** the program exits

### Requirement: Form navigation
Forms SHALL move between fields with tab, shift+tab and the up and down arrows, wrapping at either end; change options with left and right; and return to the menu with esc.

#### Scenario: Enter
- **WHEN** the user presses enter on a field other than the button
- **THEN** focus moves to the next field

#### Scenario: Submitting
- **WHEN** the user presses enter on the button
- **THEN** the form shows a progress message, ignores further keys other than ctrl+c, and then opens the results screen

### Requirement: Input limits
The TUI SHALL clamp counts to 1–10 for JWKs, 1–100 for client credentials and 1–20 for PKCE pairs, and secret lengths to 16–64 bytes.

#### Scenario: Blank or invalid count
- **WHEN** the count is blank or not a number
- **THEN** one artifact is generated

### Requirement: JWK options
The JWK form SHALL offer every supported key type, toggles for Base64, PEM and JWKS output, and an optional output directory and file name.

#### Scenario: Output directory set
- **WHEN** an output directory is given
- **THEN** keys are written with the same names and modes as the CLI, the results screen lists the paths, and the JWKS toggle has no effect

### Requirement: Results screen
The TUI SHALL show results in a scrollable view, and esc or `q` SHALL return to the menu.

#### Scenario: Value longer than the terminal is wide
- **WHEN** a line does not fit the terminal width
- **THEN** it is broken into several lines at that width, so text selected with the mouse contains the added line breaks

#### Scenario: Errors
- **WHEN** generation or decoding fails
- **THEN** the results screen shows the error message
