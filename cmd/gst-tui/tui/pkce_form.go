package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/reecewilliams7/go-security-tools/pkce"
)

type pkceField int

const (
	pkceFieldCount  pkceField = iota // count text input
	pkceFieldSubmit                  // generate button
	pkceNumFields                    // sentinel
)

type pkceFormModel struct {
	focused    pkceField
	countInput textinput.Model
	generating bool
}

func newPKCEFormModel() pkceFormModel {
	count := textinput.New()
	count.Placeholder = "1"
	count.CharLimit = 2
	count.Width = 5
	count.Focus()

	return pkceFormModel{
		focused:    pkceFieldCount,
		countInput: count,
	}
}

func (m pkceFormModel) update(msg tea.Msg) (pkceFormModel, tea.Cmd) {
	if m.generating {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m, navigate(screenMenu)
		case "tab", "down":
			m = m.moveFocus(1)
			return m, nil
		case "shift+tab", "up":
			m = m.moveFocus(-1)
			return m, nil
		case "enter":
			if m.focused == pkceFieldSubmit {
				m.generating = true
				return m, m.submitCmd()
			}
			m = m.moveFocus(1)
			return m, nil
		}
	}

	var cmd tea.Cmd
	if m.focused == pkceFieldCount {
		m.countInput, cmd = m.countInput.Update(msg)
	}
	return m, cmd
}

func (m pkceFormModel) moveFocus(delta int) pkceFormModel {
	next := int(m.focused) + delta
	if next < 0 {
		next = int(pkceNumFields) - 1
	} else if next >= int(pkceNumFields) {
		next = 0
	}
	m.focused = pkceField(next)

	if m.focused == pkceFieldCount {
		m.countInput.Focus()
	} else {
		m.countInput.Blur()
	}
	return m
}

func (m pkceFormModel) submitCmd() tea.Cmd {
	countStr := m.countInput.Value()
	if countStr == "" {
		countStr = "1"
	}
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 1 {
		count = 1
	}
	if count > 20 {
		count = 20
	}

	return func() tea.Msg {
		creator := pkce.NewS256Creator()
		r := result{title: "PKCE pairs", status: "Method: S256"}
		for i := 1; i <= count; i++ {
			pair, err := creator.Create()
			if err != nil {
				return showError("Creating PKCE pair", err)
			}
			r.sections = append(r.sections,
				section{title: fmt.Sprintf("Pair %d · Code verifier", i), body: pair.CodeVerifier},
				section{title: fmt.Sprintf("Pair %d · Code challenge", i), body: pair.CodeChallenge},
			)
		}
		return showResult(r)
	}
}

func (m pkceFormModel) page(width int) page {
	body := renderInput(m.focused == pkceFieldCount, "Count", m.countInput, width) +
		renderButton(m.focused == pkceFieldSubmit, "Generate")
	return page{title: "Create PKCE", body: body, help: []key{{"tab/↑/↓", "move"}, {"enter", "confirm"}, {"esc", "back"}}}
}
