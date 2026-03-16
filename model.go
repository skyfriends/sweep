package main

import (
	"fmt"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"
)

type model struct {
	result      ScanResult
	cursor      int
	err         error
	loading     bool
	spinner     spinner.Model
	width       int
	height      int
	confirmKill bool
	killTarget  string
	quitting    bool
}

type scanCompleteMsg struct {
	result ScanResult
	err    error
}

// doScan returns a tea.Cmd that scans processes and docker containers.
func doScan() tea.Cmd {
	return func() tea.Msg {
		procs, err := ScanProcesses()
		if err != nil {
			return scanCompleteMsg{err: err}
		}
		containers, dockerErr := ScanDocker()
		if dockerErr != nil {
			// Docker scan failure is non-fatal; proceed with empty containers.
			containers = nil
		}
		result := BuildScanResult(procs, containers)
		return scanCompleteMsg{result: result}
	}
}

// initialModel creates the starting application model.
func initialModel() model {
	s := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(spinnerStyle),
	)
	return model{
		loading: true,
		spinner: s,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, doScan())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		key := msg.String()

		// If we are in kill confirmation mode, only handle y/n/esc.
		if m.confirmKill {
			switch key {
			case "y":
				m.confirmKill = false
				cmd := m.executeKill()
				return m, cmd
			case "n", "escape":
				m.confirmKill = false
				return m, nil
			}
			return m, nil
		}

		switch key {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			total := m.totalRows()
			if m.cursor < total-1 {
				m.cursor++
			}
		case "enter", " ":
			m.toggleExpand()
		case "K":
			m.initiateGroupKill()
		case "x":
			m.initiateProcessKill()
		case "r":
			m.loading = true
			return m, tea.Batch(m.spinner.Tick, doScan())
		case "d":
			m.toggleDocker()
		}

	case scanCompleteMsg:
		m.loading = false
		m.err = msg.err
		m.result = msg.result
		if m.cursor >= m.totalRows() && m.totalRows() > 0 {
			m.cursor = m.totalRows() - 1
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

// totalRows counts all navigable rows in the current view.
func (m model) totalRows() int {
	rows := 0
	for _, g := range m.result.Groups {
		rows++ // group header
		if g.Expanded {
			rows += len(g.Procs)
		}
	}
	// Orphans group (only shown if it has processes).
	if len(m.result.Orphans.Procs) > 0 {
		rows++ // orphan header
		if m.result.Orphans.Expanded {
			rows += len(m.result.Orphans.Procs)
		}
	}
	// Docker section (only shown if there are containers).
	if len(m.result.Containers) > 0 {
		rows++ // docker header
		// Docker containers are always shown when there are any (toggle handled via Expanded on a virtual flag).
		// We use a simple approach: docker section is always expanded in row count.
		rows += len(m.result.Containers)
	}
	return rows
}

// selectedItem returns what the cursor is pointing at.
// kind is one of "group", "process", "orphan-header", "orphan-process", "docker-header", "docker-container".
// groupIdx and procIdx are the relevant indices.
func (m model) selectedItem() (kind string, groupIdx int, procIdx int) {
	row := 0
	for gi, g := range m.result.Groups {
		if row == m.cursor {
			return "group", gi, -1
		}
		row++
		if g.Expanded {
			for pi := range g.Procs {
				if row == m.cursor {
					return "process", gi, pi
				}
				row++
			}
		}
	}
	if len(m.result.Orphans.Procs) > 0 {
		if row == m.cursor {
			return "orphan-header", -1, -1
		}
		row++
		if m.result.Orphans.Expanded {
			for pi := range m.result.Orphans.Procs {
				if row == m.cursor {
					return "orphan-process", -1, pi
				}
				row++
			}
		}
	}
	if len(m.result.Containers) > 0 {
		if row == m.cursor {
			return "docker-header", -1, -1
		}
		row++
		for ci := range m.result.Containers {
			if row == m.cursor {
				return "docker-container", -1, ci
			}
			row++
		}
	}
	return "", -1, -1
}

// toggleExpand toggles expansion of the selected group/section.
func (m *model) toggleExpand() {
	kind, gi, _ := m.selectedItem()
	switch kind {
	case "group":
		m.result.Groups[gi].Expanded = !m.result.Groups[gi].Expanded
	case "orphan-header":
		m.result.Orphans.Expanded = !m.result.Orphans.Expanded
	case "docker-header":
		// Toggle docker expansion handled here too.
		m.toggleDocker()
	}
}

// toggleDocker is a no-op toggle since docker is always expanded in this model.
// We repurpose it by toggling the docker section visibility via a flag stored in Orphans.Selected
// (reusing the field). Actually let's just do nothing for now - docker rows are always visible.
func (m *model) toggleDocker() {
	// Docker containers are always shown; this is intentional.
}

// initiateGroupKill sets up kill confirmation for the selected group.
func (m *model) initiateGroupKill() {
	kind, gi, _ := m.selectedItem()
	switch kind {
	case "group":
		g := m.result.Groups[gi]
		m.confirmKill = true
		m.killTarget = fmt.Sprintf("all %d processes in %s", len(g.Procs), g.Name)
	case "orphan-header":
		m.confirmKill = true
		m.killTarget = fmt.Sprintf("all %d orphaned processes", len(m.result.Orphans.Procs))
	}
}

// initiateProcessKill sets up kill confirmation for a single process or container.
func (m *model) initiateProcessKill() {
	kind, gi, pi := m.selectedItem()
	switch kind {
	case "process":
		p := m.result.Groups[gi].Procs[pi]
		m.confirmKill = true
		m.killTarget = fmt.Sprintf("PID %d (%s)", p.PID, p.TypeLabel)
	case "orphan-process":
		p := m.result.Orphans.Procs[pi]
		m.confirmKill = true
		m.killTarget = fmt.Sprintf("PID %d (%s)", p.PID, p.TypeLabel)
	case "docker-container":
		c := m.result.Containers[pi]
		m.confirmKill = true
		m.killTarget = fmt.Sprintf("container %s (%s)", c.Name, c.Image)
	case "group":
		// Pressing x on a group header kills the whole group.
		m.initiateGroupKill()
	case "orphan-header":
		m.initiateGroupKill()
	}
}

// executeKill performs the actual kill and returns a re-scan command.
func (m *model) executeKill() tea.Cmd {
	kind, gi, pi := m.selectedItem()
	return func() tea.Msg {
		switch kind {
		case "group":
			for _, p := range m.result.Groups[gi].Procs {
				_ = syscall.Kill(int(p.PID), syscall.SIGTERM)
			}
		case "process":
			p := m.result.Groups[gi].Procs[pi]
			_ = syscall.Kill(int(p.PID), syscall.SIGTERM)
		case "orphan-header":
			for _, p := range m.result.Orphans.Procs {
				_ = syscall.Kill(int(p.PID), syscall.SIGTERM)
			}
		case "orphan-process":
			p := m.result.Orphans.Procs[pi]
			_ = syscall.Kill(int(p.PID), syscall.SIGTERM)
		case "docker-container":
			c := m.result.Containers[pi]
			_ = KillContainer(c.ID)
			_ = RemoveContainer(c.ID)
		}
		// Re-scan after kill.
		procs, _ := ScanProcesses()
		containers, _ := ScanDocker()
		result := BuildScanResult(procs, containers)
		return scanCompleteMsg{result: result}
	}
}
