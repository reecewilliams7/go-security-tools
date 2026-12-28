package tui

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	internaljwt "github.com/reecewilliams7/go-security-tools/internal/jwt"
)

type jwtField int

const (
	jwtFieldToken  jwtField = iota // JWT token input
	jwtFieldSubmit                 // decode button
	jwtNumFields                   // sentinel
)

type jwtFormModel struct {
	focused    jwtField
	tokenInput textinput.Model
	decoding   bool
}

func newJWTFormModel() jwtFormModel {
	token := textinput.New()
	token.Placeholder = "Paste JWT token here…"
	token.CharLimit = 8192
	token.Width = 60
	token.Focus()

	return jwtFormModel{
		focused:    jwtFieldToken,
		tokenInput: token,
	}
}

func (m jwtFormModel) update(msg tea.Msg) (jwtFormModel, tea.Cmd) {
	if m.decoding {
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
			if m.focused == jwtFieldSubmit {
				m.decoding = true
				return m, m.submitCmd()
			}
			m = m.moveFocus(1)
			return m, nil
		}
	}

	var cmd tea.Cmd
	if m.focused == jwtFieldToken {
		m.tokenInput, cmd = m.tokenInput.Update(msg)
	}
	return m, cmd
}

func (m jwtFormModel) moveFocus(delta int) jwtFormModel {
	next := int(m.focused) + delta
	if next < 0 {
		next = int(jwtNumFields) - 1
	} else if next >= int(jwtNumFields) {
		next = 0
	}
	m.focused = jwtField(next)

	if m.focused == jwtFieldToken {
		m.tokenInput.Focus()
	} else {
		m.tokenInput.Blur()
	}
	return m
}

func (m jwtFormModel) submitCmd() tea.Cmd {
	token := strings.TrimSpace(m.tokenInput.Value())

	return func() tea.Msg {
		if token == "" {
			return showError("Decoding JWT", errors.New("no token provided"))
		}
		decoded, err := internaljwt.Decode(token)
		if err != nil {
			return showError("Decoding JWT", err)
		}
		headerJSON, err := json.MarshalIndent(decoded.Header, "", "  ")
		if err != nil {
			return showError("Formatting JWT header", err)
		}
		payloadJSON, err := json.MarshalIndent(decoded.Payload, "", "  ")
		if err != nil {
			return showError("Formatting JWT payload", err)
		}

		r := result{
			title: "Decoded JWT",
			sections: []section{
				{title: "Header", body: string(headerJSON)},
				{title: "Payload", body: string(payloadJSON)},
			},
		}
		const layout = "2006-01-02 15:04:05 UTC"
		switch {
		case decoded.ExpiresAt == nil:
			r.status = "No expiry claim (exp)"
		case decoded.IsExpired:
			r.status, r.warn = "Expired at "+decoded.ExpiresAt.Format(layout), true
		default:
			r.status = "Not expired: expires at " + decoded.ExpiresAt.Format(layout)
		}
		r.status += " · signature not verified"
		return showResult(r)
	}
}

func (m jwtFormModel) page(width int) page {
	body := renderInput(m.focused == jwtFieldToken, "JWT", m.tokenInput, width) +
		renderButton(m.focused == jwtFieldSubmit, "Decode")
	return page{title: "Decode JWT", body: body, help: []key{{"tab/↑/↓", "move"}, {"enter", "confirm"}, {"esc", "back"}}}
}
