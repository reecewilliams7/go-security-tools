package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type menuModel struct {
	cursor int
}

var menuItems = []struct {
	label       string
	description string
}{
	{"Create JWK", "Generate JSON Web Keys (RSA, ECDSA, OKP, HMAC)"},
	{"Create Client Credentials", "Generate OAuth 2.0 client ID and secret pair"},
	{"Create PKCE", "Generate PKCE code verifier and challenge pairs (RFC 7636)"},
	{"Decode JWT", "Decode and inspect a JSON Web Token"},
	{"Quit", "Exit the application"},
}

func (m menuModel) update(msg tea.Msg) (menuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(menuItems)-1 {
				m.cursor++
			}
		case "enter", " ":
			switch m.cursor {
			case 0:
				return m, navigate(screenJWKForm)
			case 1:
				return m, navigate(screenCCForm)
			case 2:
				return m, navigate(screenPKCEForm)
			case 3:
				return m, navigate(screenJWTForm)
			case 4:
				return m, tea.Quit
			}
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m menuModel) page() page {
	var sb strings.Builder
	for i, item := range menuItems {
		if i == m.cursor {
			sb.WriteString(focusStyle.Render("▶ " + item.label))
			sb.WriteString("\n")
			sb.WriteString(mutedStyle.Render("  " + item.description))
		} else {
			sb.WriteString(textStyle.Render("  " + item.label))
		}
		sb.WriteString("\n")
	}
	return page{
		title: "What would you like to do?",
		body:  sb.String(),
		help:  []key{{"↑/↓", "navigate"}, {"enter", "select"}, {"q", "quit"}},
	}
}
