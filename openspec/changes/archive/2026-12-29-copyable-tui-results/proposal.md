# Proposal

## Why

The TUI breaks long values at the terminal width before drawing them. Selecting an
RSA JWK or JWKS with the mouse therefore copies line breaks inside JSON strings, and
the result does not parse. The screens also use very little of Lip Gloss, so they
look plain and focus is easy to miss.

## What Changes

- Each artifact on the results screen becomes a section that can be selected.
- `c` copies the selected section exactly as generated.
- `p` prints the selected section on the normal screen, where mouse selection is safe.
- Lines wrapped for display are marked, and wrapping no longer splits characters.
- All screens share a Lip Gloss frame: banner, bordered panel, clear focus and key
  hints, with colours for light and dark terminals. A spinner shows while keys generate.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: exact copying and printing of results, and the shared visual style.

## Impact

`cmd/gst-tui/tui`. `atotto/clipboard`, `go-osc52` and `charmbracelet/x/ansi` change
from indirect to direct dependencies at the same versions. The CLI and web UI already
output intact JSON and are unchanged.
