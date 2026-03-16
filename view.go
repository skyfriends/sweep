package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	if m.loading {
		s := fmt.Sprintf("\n  %s Scanning processes...\n", m.spinner.View())
		v := tea.NewView(s)
		v.AltScreen = true
		return v
	}

	if m.err != nil {
		s := errorStyle.Render(fmt.Sprintf("\n  Error: %v\n", m.err))
		v := tea.NewView(s)
		v.AltScreen = true
		return v
	}

	var b strings.Builder
	w := m.width
	if w <= 0 {
		w = 80
	}

	// Title bar.
	title := titleStyle.Render("Sweep " + version)
	b.WriteString("\n  " + title + "\n")

	// Summary line.
	totalProcs := 0
	for _, g := range m.result.Groups {
		totalProcs += len(g.Procs)
	}
	totalProcs += len(m.result.Orphans.Procs)

	summary := fmt.Sprintf("  CPU: %s  MEM: %s  Processes: %d  Containers: %d",
		formatCPU(m.result.TotalCPU),
		formatMem(m.result.TotalMem),
		totalProcs,
		len(m.result.Containers),
	)
	b.WriteString(summaryStyle.Render(summary) + "\n\n")

	// Track the current row for cursor highlighting.
	row := 0

	// Project groups.
	for gi, g := range m.result.Groups {
		arrow := "▸"
		if g.Expanded {
			arrow = "▾"
		}
		header := fmt.Sprintf("  %s %s    %d processes   CPU: %s   MEM: %s",
			arrow,
			g.Name,
			len(g.Procs),
			formatCPU(g.TotalCPU),
			formatMem(g.TotalMem),
		)
		header = groupStyle.Render(header)
		if row == m.cursor {
			header = selectedStyle.Render(header)
		}
		b.WriteString(truncate(header, w) + "\n")
		row++

		if g.Expanded {
			for pi, p := range g.Procs {
				connector := "├─"
				if pi == len(g.Procs)-1 {
					connector = "└─"
				}
				typeColor := lipgloss.NewStyle().Foreground(lipgloss.Color(p.Type.Color()))
				line := fmt.Sprintf("    %s %s (PID %d)  CPU: %s  MEM: %s",
					connector,
					typeColor.Render(p.TypeLabel),
					p.PID,
					formatCPU(p.CPUPercent),
					formatMem(p.MemRSS),
				)
				_ = gi // suppress unused warning
				if row == m.cursor {
					line = selectedStyle.Render(line)
				} else {
					line = processStyle.Render(line)
				}
				b.WriteString(truncate(line, w) + "\n")
				row++
			}
		}
	}

	// Orphans group.
	if len(m.result.Orphans.Procs) > 0 {
		b.WriteString("\n")
		arrow := "▸"
		if m.result.Orphans.Expanded {
			arrow = "▾"
		}
		header := fmt.Sprintf("  %s Orphaned    %d processes   CPU: %s   MEM: %s",
			arrow,
			len(m.result.Orphans.Procs),
			formatCPU(m.result.Orphans.TotalCPU),
			formatMem(m.result.Orphans.TotalMem),
		)
		header = orphanStyle.Render(header)
		if row == m.cursor {
			header = selectedStyle.Render(header)
		}
		b.WriteString(truncate(header, w) + "\n")
		row++

		if m.result.Orphans.Expanded {
			for pi, p := range m.result.Orphans.Procs {
				connector := "├─"
				if pi == len(m.result.Orphans.Procs)-1 {
					connector = "└─"
				}
				typeColor := lipgloss.NewStyle().Foreground(lipgloss.Color(p.Type.Color()))
				line := fmt.Sprintf("    %s %s (PID %d)  CPU: %s  MEM: %s",
					connector,
					typeColor.Render(p.TypeLabel),
					p.PID,
					formatCPU(p.CPUPercent),
					formatMem(p.MemRSS),
				)
				if row == m.cursor {
					line = selectedStyle.Render(line)
				} else {
					line = orphanStyle.Render(line)
				}
				b.WriteString(truncate(line, w) + "\n")
				row++
			}
		}
	}

	// Docker section.
	if len(m.result.Containers) > 0 {
		b.WriteString("\n")

		var dockerCPU float64
		var dockerMem uint64
		for _, c := range m.result.Containers {
			dockerCPU += c.CPU
			dockerMem += c.Memory
		}

		header := fmt.Sprintf("  Docker    %d containers   CPU: %s   MEM: %s",
			len(m.result.Containers),
			formatCPU(dockerCPU),
			formatMem(dockerMem),
		)
		header = dockerStyle.Render(header)
		if row == m.cursor {
			header = selectedStyle.Render(header)
		}
		b.WriteString(truncate(header, w) + "\n")
		row++

		for ci, c := range m.result.Containers {
			connector := "├─"
			if ci == len(m.result.Containers)-1 {
				connector = "└─"
			}
			stateStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#68D391"))
			if c.State != "running" {
				stateStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FC8181"))
			}
			line := fmt.Sprintf("    %s %s (%s)  %s  CPU: %s  MEM: %s",
				connector,
				c.Name,
				c.Image,
				stateStyle.Render(c.Status),
				formatCPU(c.CPU),
				formatMem(c.Memory),
			)
			if row == m.cursor {
				line = selectedStyle.Render(line)
			} else {
				line = processStyle.Render(line)
			}
			b.WriteString(truncate(line, w) + "\n")
			row++
		}
	}

	// Kill confirmation.
	if m.confirmKill {
		b.WriteString("\n")
		confirm := confirmStyle.Render(fmt.Sprintf("  Kill %s? [y]es / [n]o", m.killTarget))
		b.WriteString(confirm + "\n")
	}

	// Help bar.
	b.WriteString("\n")
	help := helpStyle.Render("  [j/k] navigate  [enter] expand  [x] kill  [K] kill group  [r] refresh  [q] quit")
	b.WriteString(help + "\n")

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

// truncate ensures a rendered string doesn't exceed the given width.
// This is a rough truncation that doesn't account for ANSI escape codes perfectly,
// but prevents lines from wrapping badly.
func truncate(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return s
	}
	// Use lipgloss width measurement which handles ANSI codes.
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	// Rough truncation: just cut the raw string. Not perfect with ANSI but acceptable.
	runes := []rune(s)
	if len(runes) > maxWidth {
		return string(runes[:maxWidth-1]) + "…"
	}
	return s
}
