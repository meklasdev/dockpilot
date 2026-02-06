package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Cyberpunk Palette
	ColorNeonGreen = lipgloss.Color("#39FF14")
	ColorNeonPink  = lipgloss.Color("#FF10F0")
	ColorCyan      = lipgloss.Color("#00FFFF")
	ColorDarkGray  = lipgloss.Color("#1a1a1a")
	ColorBlack     = lipgloss.Color("#000000")
	ColorGray      = lipgloss.Color("#666666")
	ColorWhite     = lipgloss.Color("#FFFFFF")
	ColorRed       = lipgloss.Color("#FF0000")

	// Base Styles
	AppStyle = lipgloss.NewStyle().
		Margin(1, 1).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorNeonPink)
		// Background(ColorDarkGray) // Optional: might mess with terminal opacity

	TitleStyle = lipgloss.NewStyle().
		Foreground(ColorBlack).
		Background(ColorNeonGreen).
		Bold(true).
		Padding(0, 1).
		MarginBottom(1)

	// List Styles
	TableHeaderStyle = lipgloss.NewStyle().
		Foreground(ColorCyan).
		Bold(true).
		PaddingBottom(1)

	ListItemStyle = lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(ColorWhite)
	
	SelectedListItemStyle = lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(ColorNeonGreen).
		Bold(true).
		BorderLeft(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ColorNeonPink)

	// Status Styles
	StatusRunningStyle = lipgloss.NewStyle().Foreground(ColorNeonGreen).Bold(true)
	StatusStoppedStyle = lipgloss.NewStyle().Foreground(ColorRed)
	StatusOtherStyle   = lipgloss.NewStyle().Foreground(ColorGray)

	// Help/Footer
	HelpStyle = lipgloss.NewStyle().
		Foreground(ColorGray).
		MarginTop(1).
		Italic(true)
)
