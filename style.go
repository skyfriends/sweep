package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

// Application styles.
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#68D391")).
			PaddingRight(1)

	summaryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A0AEC0"))

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#718096")).
			Bold(true).
			PaddingBottom(1)

	groupStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E2E8F0"))

	selectedStyle = lipgloss.NewStyle().
			Reverse(true)

	processStyle = lipgloss.NewStyle().
			Faint(true).
			Foreground(lipgloss.Color("#A0AEC0"))

	helpStyle = lipgloss.NewStyle().
			Faint(true).
			Foreground(lipgloss.Color("#718096"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FC8181")).
			Bold(true)

	dockerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#63B3ED"))

	orphanStyle = lipgloss.NewStyle().
			Faint(true).
			Foreground(lipgloss.Color("#718096"))

	confirmStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F6AD55")).
			PaddingTop(1).
			PaddingBottom(1)

	spinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#68D391"))
)

// formatBytes converts bytes to a human-readable string.
func formatBytes(b uint64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// formatCPU returns a color-coded CPU percentage string.
func formatCPU(pct float64) string {
	s := fmt.Sprintf("%.1f%%", pct)
	var c string
	switch {
	case pct > 25:
		c = "#FC8181" // red
	case pct > 5:
		c = "#F6E05E" // yellow
	default:
		c = "#68D391" // green
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(s)
}

// formatMem returns a color-coded memory string.
func formatMem(b uint64) string {
	s := formatBytes(b)
	const (
		mb256 = 256 * 1024 * 1024
		gb1   = 1024 * 1024 * 1024
	)
	var c string
	switch {
	case b > gb1:
		c = "#FC8181" // red
	case b > mb256:
		c = "#F6E05E" // yellow
	default:
		c = "#68D391" // green
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(s)
}
