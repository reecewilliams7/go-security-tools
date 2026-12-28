# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Menu
The TUI SHALL start in the alternate screen on a menu offering Create JWK, Create Client Credentials, Create PKCE, Decode JWT and Quit, with the version in the banner.

#### Scenario: Choosing an item
- **WHEN** the user moves with the arrow keys or `j`/`k` and presses enter or space
- **THEN** the selected form opens, or the program quits

#### Scenario: Quitting
- **WHEN** the user presses `q` on the menu, or ctrl+c on any screen
- **THEN** the program exits

### Requirement: Results screen
The TUI SHALL show each artifact as its own section in a scrollable view. Tab and shift+tab, or the right and left arrows, SHALL select a section, and esc or `q` SHALL return to the menu.

#### Scenario: Value longer than the terminal is wide
- **WHEN** a line does not fit the terminal width
- **THEN** it is wrapped for display only, and each continuation row is marked with a dashed bar

#### Scenario: Errors
- **WHEN** generation or decoding fails
- **THEN** the results screen shows the error message
