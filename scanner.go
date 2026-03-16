package main

import (
	"os/user"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// devKeywords is the set of process names and cmdline fragments that indicate
// a developer-relevant process worth scanning.
var devKeywords = []string{
	// Node / JS ecosystem
	"node", "tsx", "ts-node", "ts-node-esm", "npx",
	"next", "vite", "webpack", "esbuild", "swc", "babel",
	"rollup", "parcel", "turbo", "turbopack", "tsc", "tsserver",
	"pnpm", "npm", "yarn", "bun",
	"jest", "vitest", "playwright", "cypress",
	"prisma", "eslint", "prettier", "nodemon",
	"remix", "astro", "nuxt",
	"live-server", "http-server", "serve",
	"chokidar",
	// Go
	"go", "air", "compiledaemon",
	// Python
	"python", "python3", "pip", "uvicorn", "gunicorn", "flask", "django",
	// Ruby
	"ruby", "rails", "puma", "sidekiq", "bundle",
	// Java
	"java", "gradle", "maven", "mvn",
	// Docker
	"docker", "dockerd", "containerd", "docker-compose",
	// LSP / editors
	"typescript-language-server", "eslint_d", "prettier_d",
	"vscode", "code-server", "copilot",
}

// ScanProcesses discovers all running developer-relevant processes and returns
// them as a slice of ProcInfo. Processes that cannot be read are silently
// skipped.
func ScanProcesses() ([]ProcInfo, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}

	// Pre-compute current username so we can skip root/system processes.
	currentUser, _ := user.Current()

	var results []ProcInfo

	for _, pid := range pids {
		p, err := process.NewProcess(pid)
		if err != nil {
			continue
		}

		// Try to get the process name first (cheap check).
		name, err := p.Name()
		if err != nil {
			continue
		}

		// Get cmdline for deeper matching.
		cmdline, _ := p.Cmdline()

		if !isDevProcess(name, cmdline) {
			continue
		}

		// Skip root/system-owned processes when we can determine ownership.
		if username, err := p.Username(); err == nil {
			if username == "root" || username == "nobody" || username == "_windowserver" {
				// Allow if current user is root (unlikely but handle it).
				if currentUser == nil || currentUser.Username != username {
					continue
				}
			}
		}

		info := ProcInfo{
			PID:     pid,
			Name:    name,
			Cmdline: cmdline,
		}

		// PPID
		if ppid, err := p.Ppid(); err == nil {
			info.PPID = ppid
		}

		// Working directory
		if cwd, err := p.Cwd(); err == nil {
			info.Cwd = cwd
		}

		// CPU percent (instantaneous snapshot)
		if cpu, err := p.CPUPercent(); err == nil {
			info.CPUPercent = cpu
		}

		// Memory
		if mem, err := p.MemoryInfo(); err == nil && mem != nil {
			info.MemRSS = mem.RSS
		}
		if memPct, err := p.MemoryPercent(); err == nil {
			info.MemPercent = float64(memPct)
		}

		// Start time (gopsutil returns milliseconds since epoch)
		if createTime, err := p.CreateTime(); err == nil {
			info.StartTime = time.UnixMilli(createTime)
		}

		// Identify process type and label.
		IdentifyProcess(&info)

		results = append(results, info)
	}

	return results, nil
}

// isDevProcess returns true if the process name or cmdline matches any
// developer-relevant keyword.
func isDevProcess(name, cmdline string) bool {
	nameLower := strings.ToLower(name)
	cmdLower := strings.ToLower(cmdline)

	for _, kw := range devKeywords {
		// Check exact name match or name contains keyword.
		if nameLower == kw || strings.Contains(nameLower, kw) {
			return true
		}
		// Check cmdline contains keyword.
		if strings.Contains(cmdLower, kw) {
			return true
		}
	}
	return false
}
