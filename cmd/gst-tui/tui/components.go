package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

const (
	defaultWidth  = 80
	defaultHeight = 24
	maxPanelWidth = 80
	labelWidth    = 20
)

// key is one entry in the help line at the bottom of a screen.
type key struct{ keys, action string }

// page is what a screen contributes to the shared frame drawn by renderPage.
type page struct {
	title string
	body  string
	help  []key
}

// panelContentWidth is the space a page body has inside the panel.
func panelContentWidth(width int) int {
	return max(min(width, maxPanelWidth)-panelStyle.GetHorizontalFrameSize(), 1)
}

func renderPage(p page, version string, width int) string {
	content := titleStyle.Render(p.title) + "\n\n" + strings.TrimRight(p.body, "\n")
	panel := panelStyle.
		Width(panelContentWidth(width) + panelStyle.GetHorizontalPadding()).
		Render(content)
	return lipgloss.JoinVertical(lipgloss.Left,
		renderBanner(version, width),
		panel,
		renderHelp(p.help, width),
	)
}

// renderBanner draws the app name with a colour gradient, then the version.
func renderBanner(version string, width int) string {
	name := []rune("Go Security Tools")
	var sb strings.Builder
	sb.WriteString(" ")
	for i, r := range name {
		c := bannerColors[i*len(bannerColors)/len(name)]
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(c).Render(string(r)))
	}
	sb.WriteString(mutedStyle.Render("  " + version))
	return lipgloss.NewStyle().MaxWidth(width).Render(sb.String())
}

func renderHelp(keys []key, width int) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = keyStyle.Render(k.keys) + " " + mutedStyle.Render(k.action)
	}
	return lipgloss.NewStyle().Width(width).Padding(0, 1).
		Render(strings.Join(parts, mutedStyle.Render(" · ")))
}

func renderField(focused bool, label, value string) string {
	marker, style := "  ", mutedStyle
	if focused {
		marker, style = "▶ ", labelStyle.Bold(true)
	}
	return style.Render(fmt.Sprintf("%s%-*s", marker, labelWidth, label)) + value + "\n"
}

// renderInput draws a text input shrunk to the space left beside its label.
func renderInput(focused bool, label string, in textinput.Model, width int) string {
	const marker, prompt, cursor = 2, 2, 1
	in.Width = max(min(in.Width, width-marker-labelWidth-prompt-cursor), 1)
	in.TextStyle = textStyle
	in.PlaceholderStyle = mutedStyle
	if focused {
		in.PromptStyle = focusStyle
	} else {
		in.PromptStyle = mutedStyle
	}
	return renderField(focused, label, in.View())
}

func renderSelector(focused bool, label string, options []string, idx int) string {
	left, right := "  ", "  "
	if idx > 0 {
		left = "◀ "
	}
	if idx < len(options)-1 {
		right = " ▶"
	}
	style := textStyle
	if focused {
		style = focusStyle
	}
	value := style.Render(left + options[idx] + right)
	if len(options) > 1 {
		value += mutedStyle.Render(fmt.Sprintf("  %d/%d", idx+1, len(options)))
	}
	return renderField(focused, label, value)
}

func renderToggle(focused bool, label string, on bool) string {
	value, style := "○ off", mutedStyle
	if on {
		value, style = "● on", okStyle
	}
	if focused {
		style = style.Bold(true)
	}
	return renderField(focused, label, style.Render(value))
}

func renderButton(focused bool, label string) string {
	if focused {
		return "\n" + focusedButtonStyle.Render("▶ "+label)
	}
	return "\n" + buttonStyle.Render("  "+label)
}
