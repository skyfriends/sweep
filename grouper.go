package main

import (
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// projectMarkers are filenames and directories that indicate a project root.
var projectMarkers = []string{
	"package.json",
	"go.mod",
	"Cargo.toml",
	"pyproject.toml",
	"Gemfile",
	"pom.xml",
	"build.gradle",
	".git",
}

// projectRootCache caches directory-to-project-root lookups.
var (
	projectRootCache   = make(map[string]string)
	projectRootCacheMu sync.Mutex
)

// findProjectRoot walks up from dir looking for project markers.
// Returns the project root path, or "" if none found.
func findProjectRoot(dir string) string {
	if dir == "" {
		return ""
	}

	projectRootCacheMu.Lock()
	if cached, ok := projectRootCache[dir]; ok {
		projectRootCacheMu.Unlock()
		return cached
	}
	projectRootCacheMu.Unlock()

	result := ""
	current := dir
	for {
		for _, marker := range projectMarkers {
			path := filepath.Join(current, marker)
			if _, err := os.Stat(path); err == nil {
				result = current
				// Don't break early -- we want the deepest match starting from dir,
				// but since we walk upward, the first match is the most specific.
				goto done
			}
		}

		parent := filepath.Dir(current)
		if parent == current {
			// Reached filesystem root without finding a marker.
			break
		}
		current = parent
	}

done:
	projectRootCacheMu.Lock()
	projectRootCache[dir] = result
	projectRootCacheMu.Unlock()
	return result
}

// GroupProcesses takes a flat list of ProcInfo and groups them by project root.
// Processes without an identifiable project root are placed in the orphans group.
func GroupProcesses(procs []ProcInfo) (groups []ProcGroup, orphans ProcGroup) {
	orphans = ProcGroup{
		Name: "Orphaned",
		Path: "",
	}

	groupMap := make(map[string]*ProcGroup)

	for _, p := range procs {
		root := findProjectRoot(p.Cwd)
		if root == "" {
			orphans.Procs = append(orphans.Procs, p)
			orphans.TotalCPU += p.CPUPercent
			orphans.TotalMem += p.MemRSS
			continue
		}

		g, ok := groupMap[root]
		if !ok {
			g = &ProcGroup{
				Name: filepath.Base(root),
				Path: root,
			}
			groupMap[root] = g
		}
		g.Procs = append(g.Procs, p)
		g.TotalCPU += p.CPUPercent
		g.TotalMem += p.MemRSS
	}

	// Sort processes within orphans by MemRSS descending.
	sort.Slice(orphans.Procs, func(i, j int) bool {
		return orphans.Procs[i].MemRSS > orphans.Procs[j].MemRSS
	})

	// Collect groups and sort processes within each.
	groups = make([]ProcGroup, 0, len(groupMap))
	for _, g := range groupMap {
		sort.Slice(g.Procs, func(i, j int) bool {
			return g.Procs[i].MemRSS > g.Procs[j].MemRSS
		})
		groups = append(groups, *g)
	}

	// Sort groups by TotalMem descending (heaviest first).
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].TotalMem > groups[j].TotalMem
	})

	return groups, orphans
}

// BuildScanResult calls GroupProcesses and assembles a full ScanResult.
func BuildScanResult(procs []ProcInfo, containers []Container) ScanResult {
	groups, orphans := GroupProcesses(procs)

	var totalCPU float64
	var totalMem uint64

	for _, g := range groups {
		totalCPU += g.TotalCPU
		totalMem += g.TotalMem
	}
	totalCPU += orphans.TotalCPU
	totalMem += orphans.TotalMem

	return ScanResult{
		Groups:     groups,
		Orphans:    orphans,
		Containers: containers,
		TotalCPU:   totalCPU,
		TotalMem:   totalMem,
		ScannedAt:  time.Now(),
	}
}
