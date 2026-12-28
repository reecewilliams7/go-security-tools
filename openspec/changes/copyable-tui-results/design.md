# Design

## Context

A full-screen terminal program draws every row itself, so the terminal cannot tell a
wrapped line from a real one. Text selected with the mouse always includes those breaks.

## Goals / Non-Goals

**Goals:**
- Any artifact can leave the TUI unchanged, at any terminal width and over SSH.

**Non-Goals:**
- Making mouse selection inside the full-screen view safe. That is not possible.
- Changing what is generated, or how files are written.

## Decisions

- **Keep the original text apart from the drawn text.** Sections hold the exact
  artifact, and only the drawing code adds breaks, so copying cannot pick them up.
- **Copy by two routes.** OSC 52 reaches the user's own clipboard through SSH and
  containers but is never confirmed. The system clipboard is confirmed but is the wrong
  one over SSH, so it is skipped there. The notice says which kind of copy happened.
- **Offer printing as the fallback.** Some terminals block OSC 52. Printing on the
  normal screen lets the terminal wrap lines itself, which it undoes on selection.
- **Truncating or scrolling sideways was rejected**: it hides content and still cannot
  be selected in one go.

## Risks / Trade-offs

- Printed secrets stay in the terminal's scrollback, as with the CLI → it happens only
  when the user presses `p`.
