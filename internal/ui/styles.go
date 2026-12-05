package ui

import "github.com/charmbracelet/lipgloss"

// Palette
var (
	ColorPrimary    = lipgloss.Color("39")  // Cyan focus accent
	ColorSecondary  = lipgloss.Color("214") // Amber section highlight
	ColorMuted      = lipgloss.Color("244") // Neutral gray
	ColorSubtle     = lipgloss.Color("240") // Dim border/divider
	ColorText       = lipgloss.Color("252") // Clean light text
	ColorBrightText = lipgloss.Color("255") // High-contrast white
	ColorSurface    = lipgloss.Color("236") // Subtle bar/badge background
	ColorBorder     = lipgloss.Color("240") // Inactive border
	ColorHighlight  = lipgloss.Color("42")  // Green success
	ColorWarning    = lipgloss.Color("220") // Yellow warning
	ColorDanger     = lipgloss.Color("196") // Red error
)

// Styles definitions using Lip Gloss
var (
	AppStyle = lipgloss.NewStyle().
	Padding(0, 1)

	HeaderBarStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBrightText).
	Background(ColorSurface).
	Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorPrimary)

	SubtitleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorSecondary)

	PanelStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(ColorBorder).
	Padding(0, 1)

	ActivePanelStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(ColorPrimary).
	Padding(0, 1)

	ItemStyle = lipgloss.NewStyle().
	Foreground(ColorText)

	SelectedItemStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorPrimary)

	RequiredBadgeStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorSecondary)

	MissingFieldStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorDanger)

	SuccessBannerStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBrightText).
	Background(lipgloss.Color("22")).
	Padding(0, 1)

	ErrorBannerStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBrightText).
	Background(lipgloss.Color("88")).
	Padding(0, 1)

	HelpBarStyle = lipgloss.NewStyle().
	Foreground(ColorText).
	Background(ColorSurface).
	Padding(0, 1)

	ScoreBadgeStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBrightText).
	Background(ColorSurface).
	Padding(0, 1)
)
