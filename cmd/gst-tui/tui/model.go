package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMenu screen = iota
	screenJWKForm
	screenCCForm
	screenPKCEForm
	screenJWTForm
	screenResult
)

// navigateMsg triggers a screen transition.
type navigateMsg struct {
	to     screen
	result result
}

func navigate(to screen) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to} }
}

// Model is the root TUI model that owns all screen sub-models.
type Model struct {
	version string
	copy    clipboardFunc
	screen  screen
	menu    menuModel
	jwk     jwkFormModel
	cc      ccFormModel
	pkce    pkceFormModel
	jwt     jwtFormModel
	result  resultModel
	spinner spinner.Model
	width   int
	height  int
}

// NewModel returns the initial root model showing the main menu. version is
// shown in the banner.
func NewModel(version string) Model {
	return Model{
		version: version,
		copy:    copyToClipboard,
		screen:  screenMenu,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(focusStyle)),
		width:   defaultWidth,
		height:  defaultHeight,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.screen == screenResult {
			m.result = m.result.resize(msg.Width, msg.Height)
		}
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

	case spinner.TickMsg:
		if !m.busy() {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case navigateMsg:
		return m.handleNavigate(msg), nil
	}

	wasBusy := m.busy()
	var cmd tea.Cmd
	switch m.screen {
	case screenMenu:
		m.menu, cmd = m.menu.update(msg)
	case screenJWKForm:
		m.jwk, cmd = m.jwk.update(msg)
	case screenCCForm:
		m.cc, cmd = m.cc.update(msg)
	case screenPKCEForm:
		m.pkce, cmd = m.pkce.update(msg)
	case screenJWTForm:
		m.jwt, cmd = m.jwt.update(msg)
	case screenResult:
		m.result, cmd = m.result.update(msg)
	}
	if !wasBusy && m.busy() {
		cmd = tea.Batch(cmd, m.spinner.Tick)
	}
	return m, cmd
}

// busy reports whether the current form is waiting for its result.
func (m Model) busy() bool {
	switch m.screen {
	case screenJWKForm:
		return m.jwk.generating
	case screenCCForm:
		return m.cc.generating
	case screenPKCEForm:
		return m.pkce.generating
	case screenJWTForm:
		return m.jwt.decoding
	}
	return false
}

// View implements tea.Model.
func (m Model) View() string {
	if m.screen == screenResult {
		return m.result.view()
	}

	inner := panelContentWidth(m.width)
	var p page
	switch m.screen {
	case screenMenu:
		p = m.menu.page()
	case screenJWKForm:
		p = m.jwk.page(inner)
	case screenCCForm:
		p = m.cc.page(inner)
	case screenPKCEForm:
		p = m.pkce.page(inner)
	case screenJWTForm:
		p = m.jwt.page(inner)
	}
	if m.busy() {
		p.body = m.spinner.View() + " " + textStyle.Render("Working on it…")
		p.help = []key{{"ctrl+c", "quit"}}
	}
	return renderPage(p, m.version, m.width)
}

func (m Model) handleNavigate(nav navigateMsg) Model {
	m.screen = nav.to
	switch nav.to {
	case screenJWKForm:
		m.jwk = newJWKFormModel()
	case screenCCForm:
		m.cc = newCCFormModel()
	case screenPKCEForm:
		m.pkce = newPKCEFormModel()
	case screenJWTForm:
		m.jwt = newJWTFormModel()
	case screenMenu:
		m.menu = menuModel{}
	case screenResult:
		m.result = newResultModel(nav.result, m.copy, m.version, m.width, m.height)
	}
	return m
}
