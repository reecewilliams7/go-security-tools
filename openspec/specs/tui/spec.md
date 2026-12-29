# tui Specification

## Purpose

Defines `gst-tui`, the interactive terminal UI: how users move between screens, fill in forms and read results. Implemented in `cmd/gst-tui/tui`.

## Requirements

### Requirement: Menu
The TUI SHALL start in the alternate screen on a menu offering Create JWK, Create Client Credentials, Create PKCE, Decode JWT and Quit, with the version in the banner.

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
- **THEN** keys, and the JWKS if it is on, are written with the same names and modes as the CLI, and the results screen lists the paths

#### Scenario: Symmetric key type
- **WHEN** `HS256`, `HS384` or `HS512` is selected
- **THEN** the JWKS option is shown as unavailable and no JWKS is produced, even if it was turned on earlier

### Requirement: Results screen
The TUI SHALL show each artifact as its own section in a scrollable view. Tab and shift+tab, or the right and left arrows, SHALL select a section, and esc or `q` SHALL return to the menu.

#### Scenario: Value longer than the terminal is wide
- **WHEN** a line does not fit the terminal width
- **THEN** it is wrapped for display only, and each continuation row is marked with a dashed bar

#### Scenario: Errors
- **WHEN** generation or decoding fails
- **THEN** the results screen shows the error message

### Requirement: Exact copy
On the results screen, `c` SHALL copy the selected section exactly as it was generated, whatever the terminal width.

#### Scenario: JWKS in a narrow terminal
- **WHEN** the user selects the JWKS section in a terminal narrower than its values and presses `c`
- **THEN** the copied text is valid JSON with no added line breaks

#### Scenario: Copy that cannot be confirmed
- **WHEN** the system clipboard is unavailable, or the session runs over SSH
- **THEN** the text is sent with OSC 52 and the notice suggests pressing `p` if nothing can be pasted

### Requirement: Print to terminal
On the results screen, `p` SHALL leave the full-screen view, print the selected section unmodified, and return when the user presses enter.

#### Scenario: Selecting printed text
- **WHEN** the printed section contains a line longer than the terminal is wide
- **THEN** the program adds no line breaks to it, and wrapping is left to the terminal

### Requirement: Visual style
Every form screen and the menu SHALL share a banner, a bordered panel and a line of key hints, and all screens SHALL use colours chosen for the terminal's light or dark background.

#### Scenario: Standard terminal
- **WHEN** the terminal is 80 columns by 24 rows
- **THEN** every screen fits without being cut off

#### Scenario: Waiting for a result
- **WHEN** a form has been submitted and the result is not ready
- **THEN** an animated spinner is shown
