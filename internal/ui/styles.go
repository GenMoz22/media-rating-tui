package ui

import "github.com/charmbracelet/lipgloss"

// Palette
var (
	ColorPrimary    = lipgloss.Color("39")  // Cyan
	ColorSecondary  = lipgloss.Color("214") // Amber/Yellow
	ColorMuted      = lipgloss.Color("240") // Dark Gray
	ColorSubtle     = lipgloss.Color("245") // Light Gray
	ColorText       = lipgloss.Color("255") // White
	ColorBackground = lipgloss.Color("235") // Dark Slate Background
	ColorBorder     = lipgloss.Color("62")  // Purple/Blue Border
	ColorHighlight  = lipgloss.Color("42")  // Green Success
	ColorDanger     = lipgloss.Color("196") // Red
)

// Styles definitions using Lip Gloss
var (
	AppStyle = lipgloss.NewStyle().
	Padding(1, 2)

	TitleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorPrimary).
	BorderStyle(lipgloss.NormalBorder()).
	BorderBottom(true).
	BorderForeground(ColorBorder).
	PaddingBottom(0).
	MarginBottom(1)

	SubtitleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorSecondary)

	PanelStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(ColorBorder).
	Padding(1, 2).
	MarginBottom(1)

	ActivePanelStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(ColorPrimary).
	Padding(1, 2).
	MarginBottom(1)

	ItemStyle = lipgloss.NewStyle().
	PaddingLeft(2)

	SelectedItemStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorPrimary).
	SetString("> ")

	HelpBarStyle = lipgloss.NewStyle().
	Foreground(ColorMuted).
	Background(lipgloss.Color("237")).
	Padding(0, 1).
	MarginTop(1)

	ScoreBadgeStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorText).
	Background(ColorBorder).
	Padding(0, 1)
)
