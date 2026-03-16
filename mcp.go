package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// plainBytes converts bytes to a human-readable string without ANSI styling.
func plainBytes(b uint64) string {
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

// plainCPU returns a plain-text CPU percentage string.
func plainCPU(pct float64) string {
	return fmt.Sprintf("%.1f%%", pct)
}

// plainDuration returns a human-readable duration since the given start time.
func plainDuration(start time.Time) string {
	if start.IsZero() {
		return "unknown"
	}
	d := time.Since(start)
	switch {
	case d >= 24*time.Hour:
		days := int(d.Hours() / 24)
		hours := int(d.Hours()) % 24
		return fmt.Sprintf("%dd %dh", days, hours)
	case d >= time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	case d >= time.Minute:
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	default:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
}

// mcpScan is a helper that runs a full process + docker scan and returns the result.
func mcpScan() (ScanResult, error) {
	procs, err := ScanProcesses()
	if err != nil {
		return ScanResult{}, fmt.Errorf("process scan failed: %w", err)
	}
	containers, _ := ScanDocker()
	return BuildScanResult(procs, containers), nil
}

// formatGroup renders a process group as plain text.
func formatGroup(g ProcGroup) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("  %s (%s)\n", g.Name, g.Path))
	sb.WriteString(fmt.Sprintf("    Processes: %d | CPU: %s | Memory: %s\n", len(g.Procs), plainCPU(g.TotalCPU), plainBytes(g.TotalMem)))
	for _, p := range g.Procs {
		uptime := plainDuration(p.StartTime)
		sb.WriteString(fmt.Sprintf("    - PID %d [%s] %s | CPU: %s | Mem: %s | Uptime: %s\n",
			p.PID, p.TypeLabel, p.Name, plainCPU(p.CPUPercent), plainBytes(p.MemRSS), uptime))
	}
	return sb.String()
}

// handleSweepScan handles the sweep_scan tool.
func handleSweepScan(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := mcpScan()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	filterGroup, _ := request.GetArguments()["group"].(string)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Sweep Scan @ %s\n", result.ScannedAt.Format("15:04:05")))
	sb.WriteString(fmt.Sprintf("Total: %d groups, %d orphaned processes, %d containers\n",
		len(result.Groups), len(result.Orphans.Procs), len(result.Containers)))
	sb.WriteString(fmt.Sprintf("System: CPU %s | Memory %s\n\n", plainCPU(result.TotalCPU), plainBytes(result.TotalMem)))

	matched := false
	for _, g := range result.Groups {
		if filterGroup != "" && !strings.EqualFold(g.Name, filterGroup) {
			continue
		}
		matched = true
		sb.WriteString(formatGroup(g))
		sb.WriteString("\n")
	}

	if filterGroup != "" && !matched {
		sb.WriteString(fmt.Sprintf("No group found matching %q\n\n", filterGroup))
	}

	if filterGroup == "" {
		if len(result.Orphans.Procs) > 0 {
			sb.WriteString("Orphaned Processes:\n")
			for _, p := range result.Orphans.Procs {
				sb.WriteString(fmt.Sprintf("  - PID %d [%s] %s | CPU: %s | Mem: %s | Uptime: %s\n",
					p.PID, p.TypeLabel, p.Name, plainCPU(p.CPUPercent), plainBytes(p.MemRSS), plainDuration(p.StartTime)))
			}
			sb.WriteString("\n")
		}

		if len(result.Containers) > 0 {
			sb.WriteString("Docker Containers:\n")
			for _, c := range result.Containers {
				sb.WriteString(fmt.Sprintf("  - %s (%s) [%s] | CPU: %s | Mem: %s\n",
					c.Name, c.Image, c.State, plainCPU(c.CPU), plainBytes(c.Memory)))
			}
			sb.WriteString("\n")
		}
	}

	// Inline recommendations
	var recs []string
	const gb1 = 1024 * 1024 * 1024
	for _, g := range result.Groups {
		if g.TotalMem > gb1 {
			recs = append(recs, fmt.Sprintf("- %s is using %s of memory (>1 GB)", g.Name, plainBytes(g.TotalMem)))
		}
		for _, p := range g.Procs {
			if !p.StartTime.IsZero() && time.Since(p.StartTime) > 24*time.Hour {
				recs = append(recs, fmt.Sprintf("- PID %d (%s in %s) has been running for %s", p.PID, p.Name, g.Name, plainDuration(p.StartTime)))
			}
		}
	}
	if len(recs) > 0 {
		sb.WriteString("Recommendations:\n")
		for _, r := range recs {
			sb.WriteString(r + "\n")
		}
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// handleSweepStatus handles the sweep_status tool.
func handleSweepStatus(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := mcpScan()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	totalProcs := 0
	for _, g := range result.Groups {
		totalProcs += len(g.Procs)
	}
	totalProcs += len(result.Orphans.Procs)

	var sb strings.Builder
	sb.WriteString("Sweep Status\n")
	sb.WriteString(fmt.Sprintf("  Dev processes: %d\n", totalProcs))
	sb.WriteString(fmt.Sprintf("  Project groups: %d\n", len(result.Groups)))
	sb.WriteString(fmt.Sprintf("  Orphaned: %d\n", len(result.Orphans.Procs)))
	sb.WriteString(fmt.Sprintf("  Containers: %d\n", len(result.Containers)))
	sb.WriteString(fmt.Sprintf("  Total CPU: %s\n", plainCPU(result.TotalCPU)))
	sb.WriteString(fmt.Sprintf("  Total Memory: %s\n", plainBytes(result.TotalMem)))

	// Warnings
	var warnings []string
	const (
		gb1   = 1024 * 1024 * 1024
		mb256 = 256 * 1024 * 1024
	)

	for _, g := range result.Groups {
		if g.TotalMem > gb1 {
			warnings = append(warnings, fmt.Sprintf("High memory: %s is using %s", g.Name, plainBytes(g.TotalMem)))
		}
	}
	if len(result.Orphans.Procs) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d orphaned processes with no project root", len(result.Orphans.Procs)))
	}
	for _, g := range result.Groups {
		for _, p := range g.Procs {
			if !p.StartTime.IsZero() && time.Since(p.StartTime) > 24*time.Hour {
				warnings = append(warnings, fmt.Sprintf("Stale: PID %d (%s) running for %s", p.PID, p.Name, plainDuration(p.StartTime)))
			}
		}
	}
	for _, c := range result.Containers {
		if c.State == "exited" || c.State == "dead" {
			warnings = append(warnings, fmt.Sprintf("Stopped container: %s (%s)", c.Name, c.State))
		}
	}
	if result.TotalCPU > 80 {
		warnings = append(warnings, fmt.Sprintf("High system CPU pressure: %s across dev processes", plainCPU(result.TotalCPU)))
	}
	if result.TotalMem > 4*gb1 {
		warnings = append(warnings, fmt.Sprintf("High system memory pressure: %s across dev processes", plainBytes(result.TotalMem)))
	}

	if len(warnings) > 0 {
		sb.WriteString("\nWarnings:\n")
		for _, w := range warnings {
			sb.WriteString(fmt.Sprintf("  - %s\n", w))
		}
	} else {
		sb.WriteString("\nNo warnings - system looks healthy.\n")
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// handleSweepKill handles the sweep_kill tool.
func handleSweepKill(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := request.GetArguments()

	pidRaw, ok := args["pid"]
	if !ok {
		return mcp.NewToolResultError("missing required parameter: pid"), nil
	}
	pidFloat, ok := pidRaw.(float64)
	if !ok {
		return mcp.NewToolResultError("pid must be a number"), nil
	}
	pid := int32(pidFloat)

	force, _ := args["force"].(bool)

	var err error
	if force {
		err = ForceKillProcess(pid)
	} else {
		err = KillProcess(pid)
	}

	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to kill PID %d: %s", pid, err.Error())), nil
	}

	signal := "SIGTERM"
	if force {
		signal = "SIGKILL"
	}
	return mcp.NewToolResultText(fmt.Sprintf("Sent %s to PID %d successfully.", signal, pid)), nil
}

// handleSweepKillGroup handles the sweep_kill_group tool.
func handleSweepKillGroup(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := request.GetArguments()

	groupName, ok := args["group"].(string)
	if !ok || groupName == "" {
		return mcp.NewToolResultError("missing required parameter: group"), nil
	}

	result, err := mcpScan()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	for _, g := range result.Groups {
		if strings.EqualFold(g.Name, groupName) {
			killed, errs := KillGroup(g)
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("Killed %d/%d processes in group %q.\n", killed, len(g.Procs), g.Name))
			for _, e := range errs {
				sb.WriteString(fmt.Sprintf("  Error: %s\n", e.Error()))
			}
			return mcp.NewToolResultText(sb.String()), nil
		}
	}

	return mcp.NewToolResultError(fmt.Sprintf("no group found matching %q", groupName)), nil
}

// handleSweepKillOrphans handles the sweep_kill_orphans tool.
func handleSweepKillOrphans(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := mcpScan()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if len(result.Orphans.Procs) == 0 {
		return mcp.NewToolResultText("No orphaned processes found."), nil
	}

	killed, errs := KillGroup(result.Orphans)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Killed %d/%d orphaned processes.\n", killed, len(result.Orphans.Procs)))
	for _, e := range errs {
		sb.WriteString(fmt.Sprintf("  Error: %s\n", e.Error()))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

// handleSweepDocker handles the sweep_docker tool.
func handleSweepDocker(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := request.GetArguments()

	action, _ := args["action"].(string)
	if action == "" {
		action = "list"
	}
	containerArg, _ := args["container"].(string)

	switch action {
	case "list":
		containers, err := ScanDocker()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("docker scan failed: %s", err.Error())), nil
		}
		if len(containers) == 0 {
			return mcp.NewToolResultText("No Docker containers found (Docker may not be running)."), nil
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Docker Containers (%d):\n", len(containers)))
		for _, c := range containers {
			sb.WriteString(fmt.Sprintf("  - %s [%s]\n    Image: %s | Status: %s | CPU: %s | Mem: %s\n    ID: %s\n",
				c.Name, c.State, c.Image, c.Status, plainCPU(c.CPU), plainBytes(c.Memory), c.ID))
		}
		return mcp.NewToolResultText(sb.String()), nil

	case "stop":
		if containerArg == "" {
			return mcp.NewToolResultError("container parameter is required for stop action"), nil
		}
		if err := KillContainer(containerArg); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to stop container: %s", err.Error())), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Container %s stopped successfully.", containerArg)), nil

	case "remove":
		if containerArg == "" {
			return mcp.NewToolResultError("container parameter is required for remove action"), nil
		}
		if err := RemoveContainer(containerArg); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to remove container: %s", err.Error())), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Container %s removed successfully.", containerArg)), nil

	default:
		return mcp.NewToolResultError(fmt.Sprintf("unknown action %q - use list, stop, or remove", action)), nil
	}
}

// handleSweepRecommendations handles the sweep_recommendations tool.
func handleSweepRecommendations(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := mcpScan()
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	const (
		gb1   = uint64(1024 * 1024 * 1024)
		mb256 = uint64(256 * 1024 * 1024)
		gb4   = uint64(4 * 1024 * 1024 * 1024)
	)

	type rec struct {
		Priority string
		Message  string
		Action   string
	}
	var recs []rec

	// High memory groups
	for _, g := range result.Groups {
		if g.TotalMem > gb1 {
			recs = append(recs, rec{
				Priority: "HIGH",
				Message:  fmt.Sprintf("Group %q is using %s of memory", g.Name, plainBytes(g.TotalMem)),
				Action:   fmt.Sprintf("Run sweep_kill_group with group=%q to free memory", g.Name),
			})
		}
	}

	// Idle but memory-hungry processes
	for _, g := range result.Groups {
		for _, p := range g.Procs {
			if p.CPUPercent < 1.0 && p.MemRSS > mb256 {
				recs = append(recs, rec{
					Priority: "MEDIUM",
					Message:  fmt.Sprintf("PID %d (%s in %s) is idle (CPU %s) but using %s memory", p.PID, p.Name, g.Name, plainCPU(p.CPUPercent), plainBytes(p.MemRSS)),
					Action:   fmt.Sprintf("Run sweep_kill with pid=%d to reclaim memory", p.PID),
				})
			}
		}
	}
	for _, p := range result.Orphans.Procs {
		if p.CPUPercent < 1.0 && p.MemRSS > mb256 {
			recs = append(recs, rec{
				Priority: "MEDIUM",
				Message:  fmt.Sprintf("Orphaned PID %d (%s) is idle but using %s memory", p.PID, p.Name, plainBytes(p.MemRSS)),
				Action:   fmt.Sprintf("Run sweep_kill with pid=%d to reclaim memory", p.PID),
			})
		}
	}

	// Long-running processes (>24h)
	for _, g := range result.Groups {
		for _, p := range g.Procs {
			if !p.StartTime.IsZero() && time.Since(p.StartTime) > 24*time.Hour {
				recs = append(recs, rec{
					Priority: "LOW",
					Message:  fmt.Sprintf("PID %d (%s in %s) has been running for %s", p.PID, p.Name, g.Name, plainDuration(p.StartTime)),
					Action:   fmt.Sprintf("Run sweep_kill with pid=%d if no longer needed", p.PID),
				})
			}
		}
	}

	// Stopped/exited Docker containers
	for _, c := range result.Containers {
		if c.State == "exited" || c.State == "dead" || c.State == "created" {
			recs = append(recs, rec{
				Priority: "LOW",
				Message:  fmt.Sprintf("Container %s is %s", c.Name, c.State),
				Action:   fmt.Sprintf("Run sweep_docker with action=remove, container=%s to clean up", c.Name),
			})
		}
	}

	// Orphaned processes
	if len(result.Orphans.Procs) > 0 {
		recs = append(recs, rec{
			Priority: "MEDIUM",
			Message:  fmt.Sprintf("%d orphaned processes running with no identifiable project root", len(result.Orphans.Procs)),
			Action:   "Run sweep_kill_orphans to clean up, or sweep_scan to inspect them first",
		})
	}

	// Overall system pressure
	if result.TotalMem > gb4 {
		recs = append(recs, rec{
			Priority: "HIGH",
			Message:  fmt.Sprintf("Dev processes are consuming %s total memory", plainBytes(result.TotalMem)),
			Action:   "Consider killing unused groups with sweep_kill_group",
		})
	}
	if result.TotalCPU > 80 {
		recs = append(recs, rec{
			Priority: "HIGH",
			Message:  fmt.Sprintf("Dev processes are consuming %s total CPU", plainCPU(result.TotalCPU)),
			Action:   "Consider killing high-CPU processes with sweep_kill",
		})
	}

	var sb strings.Builder
	sb.WriteString("Sweep Recommendations\n")
	sb.WriteString(fmt.Sprintf("Scanned: %d groups, %d orphans, %d containers\n\n",
		len(result.Groups), len(result.Orphans.Procs), len(result.Containers)))

	if len(recs) == 0 {
		sb.WriteString("No recommendations - system looks clean.\n")
		return mcp.NewToolResultText(sb.String()), nil
	}

	// Group by priority
	for _, priority := range []string{"HIGH", "MEDIUM", "LOW"} {
		var matches []rec
		for _, r := range recs {
			if r.Priority == priority {
				matches = append(matches, r)
			}
		}
		if len(matches) == 0 {
			continue
		}
		sb.WriteString(fmt.Sprintf("[%s]\n", priority))
		for _, r := range matches {
			sb.WriteString(fmt.Sprintf("  * %s\n    -> %s\n", r.Message, r.Action))
		}
		sb.WriteString("\n")
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// runMCPServer starts the MCP server on stdio.
func runMCPServer() error {
	s := server.NewMCPServer("sweep", version,
		server.WithToolCapabilities(true),
	)

	// sweep_scan
	s.AddTool(
		mcp.NewTool("sweep_scan",
			mcp.WithDescription("Scan all running developer processes and return a structured summary grouped by project. Shows CPU, memory, and uptime for each process."),
			mcp.WithString("group", mcp.Description("Filter results to a specific project group name")),
		),
		handleSweepScan,
	)

	// sweep_status
	s.AddTool(
		mcp.NewTool("sweep_status",
			mcp.WithDescription("Quick system health check showing total dev process count, CPU/memory usage, container count, and warnings for high resource usage or stale processes."),
		),
		handleSweepStatus,
	)

	// sweep_kill
	s.AddTool(
		mcp.NewTool("sweep_kill",
			mcp.WithDescription("Kill a specific developer process by PID. Sends SIGTERM by default, or SIGKILL with force=true."),
			mcp.WithNumber("pid", mcp.Description("Process ID to kill"), mcp.Required()),
			mcp.WithBoolean("force", mcp.Description("Use SIGKILL instead of SIGTERM")),
		),
		handleSweepKill,
	)

	// sweep_kill_group
	s.AddTool(
		mcp.NewTool("sweep_kill_group",
			mcp.WithDescription("Kill all processes belonging to a named project group. Kills children before parents to avoid orphaning."),
			mcp.WithString("group", mcp.Description("Project group name (directory name) to kill"), mcp.Required()),
		),
		handleSweepKillGroup,
	)

	// sweep_kill_orphans
	s.AddTool(
		mcp.NewTool("sweep_kill_orphans",
			mcp.WithDescription("Kill all orphaned developer processes that have no identifiable project root directory."),
		),
		handleSweepKillOrphans,
	)

	// sweep_docker
	s.AddTool(
		mcp.NewTool("sweep_docker",
			mcp.WithDescription("List and manage Docker containers. Use action=list to view all containers, action=stop to stop a container, or action=remove to remove a container."),
			mcp.WithString("action", mcp.Description("Action to perform: list (default), stop, or remove")),
			mcp.WithString("container", mcp.Description("Container name or ID (required for stop and remove actions)")),
		),
		handleSweepDocker,
	)

	// sweep_recommendations
	s.AddTool(
		mcp.NewTool("sweep_recommendations",
			mcp.WithDescription("Analyze all running dev processes and Docker containers, then provide prioritized cleanup recommendations. Identifies high memory groups, idle processes, stale processes, stopped containers, orphans, and overall system pressure."),
		),
		handleSweepRecommendations,
	)

	stdioServer := server.NewStdioServer(s)
	return stdioServer.Listen(context.Background(), os.Stdin, os.Stdout)
}
