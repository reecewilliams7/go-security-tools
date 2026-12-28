package tui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// section is one artifact on the results screen. body is exactly what gets
// copied or printed; line breaks are only ever added to what is drawn.
type section struct {
	title string
	body  string
}

// result is the outcome of a submitted form.
type result struct {
	title    string
	status   string // optional one-line summary
	warn     bool   // draw status as a warning
	sections []section
}

func showResult(r result) tea.Msg {
	return navigateMsg{to: screenResult, result: r}
}

func showError(action string, err error) tea.Msg {
	return showResult(result{title: "Something went wrong", status: fmt.Sprintf("%s: %v", action, err), warn: true})
}

// copiedMsg reports the outcome of copying a section.
type copiedMsg struct {
	title     string
	confirmed bool
}

// printedMsg reports that the user has returned from the plain terminal.
type printedMsg struct{ err error }

type resultModel struct {
	result   result
	copy     clipboardFunc
	viewport viewport.Model
	selected int
	starts   []int // first drawn line of each section
	notice   string
	version  string
	width    int
	height   int
}

func newResultModel(r result, copy clipboardFunc, version string, width, height int) resultModel {
	m := resultModel{result: r, copy: copy, version: version, viewport: viewport.New(0, 0)}
	return m.resize(width, height)
}

func (m resultModel) resize(width, height int) resultModel {
	m.width, m.height = width, height
	m.viewport.Width = width
	m.viewport.Height = max(height-lipgloss.Height(m.header())-lipgloss.Height(m.footer()), 1)
	return m.redraw()
}

// redraw rebuilds the drawn content from the untouched sections.
func (m resultModel) redraw() resultModel {
	var lines []string
	m.starts = make([]int, len(m.result.sections))
	for i, s := range m.result.sections {
		m.starts[i] = len(lines)
		title, bar := labelStyle.Render("  "+s.title), mutedStyle
		if i == m.selected {
			title, bar = focusStyle.Render("▶ "+s.title), okStyle
		}
		lines = append(lines, ansi.Truncate(title, m.width, "…"))
		lines = append(lines, drawBody(s.body, m.width, bar)...)
		lines = append(lines, "")
	}
	m.viewport.SetContent(strings.Join(lines, "\n"))
	return m
}

// drawBody fits body to width for display. A solid bar marks the start of a real
// line and a dashed bar marks a continuation that is not in the original.
func drawBody(body string, width int, bar lipgloss.Style) []string {
	const gutter = 2
	var out []string
	for _, line := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
		mark := "│ "
		for _, part := range strings.Split(ansi.Hardwrap(line, max(width-gutter, 1), true), "\n") {
			out = append(out, bar.Render(mark)+textStyle.Render(part))
			mark = "┆ "
		}
	}
	return out
}

func (m resultModel) selectSection(delta int) resultModel {
	n := len(m.result.sections)
	if n == 0 {
		return m
	}
	m.selected = (m.selected + delta + n) % n
	m.notice = ""
	m = m.redraw()
	m.viewport.SetYOffset(m.starts[m.selected])
	return m
}

func (m resultModel) update(msg tea.Msg) (resultModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			return m, navigate(screenMenu)
		case "tab", "right":
			return m.selectSection(1), nil
		case "shift+tab", "left":
			return m.selectSection(-1), nil
		case "c":
			if len(m.result.sections) == 0 {
				return m, nil
			}
			s, copy := m.result.sections[m.selected], m.copy
			return m, func() tea.Msg { return copiedMsg{title: s.title, confirmed: copy(s.body)} }
		case "p":
			if len(m.result.sections) == 0 {
				return m, nil
			}
			m.notice = ""
			return m, tea.Exec(&printCommand{section: m.result.sections[m.selected]}, func(err error) tea.Msg {
				return printedMsg{err: err}
			})
		}
	case copiedMsg:
		if msg.confirmed {
			m.notice = okStyle.Render("✓ Copied " + msg.title)
		} else {
			m.notice = okStyle.Render("✓ Sent "+msg.title+" to your terminal's clipboard.") +
				mutedStyle.Render(" Nothing to paste? Press p.")
		}
		return m, nil
	case printedMsg:
		if msg.err != nil {
			m.notice = warnStyle.Render("Could not print: " + msg.err.Error())
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m resultModel) header() string {
	title := " " + titleStyle.Render(m.result.title)
	if n := len(m.result.sections); n > 1 {
		title += mutedStyle.Render(fmt.Sprintf("  %d/%d", m.selected+1, n))
	}
	lines := []string{renderBanner(m.version, m.width), ansi.Truncate(title, m.width, "…")}
	if m.result.status != "" {
		style := okStyle
		if m.result.warn {
			style = warnStyle
		}
		lines = append(lines, style.Width(m.width).Padding(0, 1).Render(m.result.status))
	}
	return strings.Join(append(lines, ""), "\n")
}

func (m resultModel) footer() string {
	keys := []key{{"esc", "menu"}}
	if len(m.result.sections) > 0 {
		keys = []key{{"c", "copy"}, {"p", "print to terminal"}, {"tab", "next"}, {"↑/↓", "scroll"}, {"esc", "menu"}}
	}
	return ansi.Truncate(" "+m.notice, m.width, "…") + "\n" + renderHelp(keys, m.width)
}

func (m resultModel) view() string {
	return m.header() + "\n" + m.viewport.View() + "\n" + m.footer()
}

// printCommand shows a section on the normal screen, outside the TUI. Long lines
// are left to the terminal to wrap, so selecting them with the mouse yields the
// original text.
type printCommand struct {
	section section
	in      io.Reader
	out     io.Writer
}

func (c *printCommand) SetStdin(r io.Reader)  { c.in = r }
func (c *printCommand) SetStdout(w io.Writer) { c.out = w }
func (c *printCommand) SetStderr(io.Writer)   {}

func (c *printCommand) Run() error {
	_, err := fmt.Fprintf(c.out, "\n%s\n\n%s\n\nPress enter to go back. ", c.section.title, strings.TrimRight(c.section.body, "\n"))
	if err != nil {
		return fmt.Errorf("writing to terminal: %w", err)
	}
	if _, err := bufio.NewReader(c.in).ReadString('\n'); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("waiting for enter: %w", err)
	}
	return nil
}
