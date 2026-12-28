package tui

import "github.com/charmbracelet/lipgloss"

// Every colour has a light and a dark variant so the UI stays readable on both
// kinds of terminal background.
var (
	colorAccent = lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#A78BFA"}
	colorFocus  = lipgloss.AdaptiveColor{Light: "#047857", Dark: "#34D399"}
	colorLabel  = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#7DD3FC"}
	colorText   = lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#E5E7EB"}
	colorMuted  = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	colorBorder = lipgloss.AdaptiveColor{Light: "#A78BFA", Dark: "#6D28D9"}
	colorWarn   = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	colorOnFill = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#111827"}

	// bannerColors run left to right across the header text.
	bannerColors = []lipgloss.AdaptiveColor{
		{Light: "#7C3AED", Dark: "#C084FC"},
		{Light: "#6D28D9", Dark: "#A78BFA"},
		{Light: "#4F46E5", Dark: "#818CF8"},
		{Light: "#2563EB", Dark: "#60A5FA"},
		{Light: "#0284C7", Dark: "#38BDF8"},
		{Light: "#0E7490", Dark: "#22D3EE"},
		{Light: "#047857", Dark: "#34D399"},
	}
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	textStyle  = lipgloss.NewStyle().Foreground(colorText)
	mutedStyle = lipgloss.NewStyle().Foreground(colorMuted)
	labelStyle = lipgloss.NewStyle().Foreground(colorLabel)
	focusStyle = lipgloss.NewStyle().Bold(true).Foreground(colorFocus)
	okStyle    = lipgloss.NewStyle().Foreground(colorFocus)
	warnStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorWarn)
	keyStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	buttonStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(colorMuted)

	focusedButtonStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Bold(true).
				Foreground(colorOnFill).
				Background(colorFocus)
)
