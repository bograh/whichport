package ui

import (
	"github.com/bograh/whichport/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

var (
	subtle    = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C66"}
	dim       = lipgloss.AdaptiveColor{Light: "#6B6B6B", Dark: "#8A8A94"}
	text      = lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#E4E4E7"}
	accent    = lipgloss.AdaptiveColor{Light: "#5A3FD6", Dark: "#9D86FF"}
	selBg     = lipgloss.AdaptiveColor{Light: "#ECE8FF", Dark: "#2A2540"}
	danger    = lipgloss.AdaptiveColor{Light: "#C62828", Dark: "#FF6B6B"}
	okColor   = lipgloss.AdaptiveColor{Light: "#2E7D32", Dark: "#5BD68A"}
	warnColor = lipgloss.AdaptiveColor{Light: "#B26A00", Dark: "#F5B94A"}

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).
			Background(accent).Padding(0, 1)
	statStyle   = lipgloss.NewStyle().Foreground(dim)
	statNum     = lipgloss.NewStyle().Foreground(text).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(warnColor)
	errStyle    = lipgloss.NewStyle().Foreground(danger)
	okStyle     = lipgloss.NewStyle().Foreground(okColor)
	dimStyle    = lipgloss.NewStyle().Foreground(dim)
	subtleStyle = lipgloss.NewStyle().Foreground(subtle)

	headerStyle = lipgloss.NewStyle().Foreground(dim).Bold(true)
	rowStyle    = lipgloss.NewStyle().Foreground(text)
	selRowStyle = lipgloss.NewStyle().Foreground(text).Background(selBg).Bold(true)
	cursorBar   = lipgloss.NewStyle().Foreground(accent).Bold(true)

	tabStyle       = lipgloss.NewStyle().Foreground(dim).Padding(0, 1)
	activeTabStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)

	detailBox = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(subtle).Padding(0, 1)
	labelStyle = lipgloss.NewStyle().Foreground(dim).Width(12)

	updateStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).
			Background(accent).Bold(true).Padding(0, 1)

	confirmStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).
			Background(danger).Bold(true).Padding(0, 1)
)

var catColors = map[scanner.Category]lipgloss.AdaptiveColor{
	scanner.CatSystem:    {Light: "#6D4AE0", Dark: "#A78BFA"},
	scanner.CatWeb:       {Light: "#0F8A5F", Dark: "#34D399"},
	scanner.CatAppServer: {Light: "#1D5FD1", Dark: "#60A5FA"},
	scanner.CatDatabase:  {Light: "#B45309", Dark: "#FBBF24"},
	scanner.CatMessaging: {Light: "#BE185D", Dark: "#F472B6"},
	scanner.CatContainer: {Light: "#0E7490", Dark: "#22D3EE"},
	scanner.CatDevTool:   {Light: "#4D7C0F", Dark: "#A3E635"},
	scanner.CatDesktop:   {Light: "#C2410C", Dark: "#FB923C"},
	scanner.CatUnknown:   {Light: "#6B7280", Dark: "#9CA3AF"},
}

func catStyle(c scanner.Category) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(catColors[c])
}

// catBadge renders "● Database" in the category colour.
func catBadge(c scanner.Category) string {
	return catStyle(c).Render("● " + c.String())
}
