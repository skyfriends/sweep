package main

import (
	"fmt"
	"sort"
	"syscall"
)

// KillProcess sends SIGTERM to a process.
func KillProcess(pid int32) error {
	err := syscall.Kill(int(pid), syscall.SIGTERM)
	if err != nil {
		if err == syscall.ESRCH {
			return fmt.Errorf("process %d has already exited", pid)
		}
		return fmt.Errorf("failed to kill process %d: %w", pid, err)
	}
	return nil
}

// ForceKillProcess sends SIGKILL to a process.
func ForceKillProcess(pid int32) error {
	err := syscall.Kill(int(pid), syscall.SIGKILL)
	if err != nil {
		if err == syscall.ESRCH {
			return fmt.Errorf("process %d has already exited", pid)
		}
		return fmt.Errorf("failed to force kill process %d: %w", pid, err)
	}
	return nil
}

// KillGroup kills all processes in a group, starting with child processes
// (higher PIDs first) to avoid orphaning.
func KillGroup(group ProcGroup) (killed int, errors []error) {
	procs := make([]ProcInfo, len(group.Procs))
	copy(procs, group.Procs)

	// Sort by PID descending so children are killed before parents.
	sort.Slice(procs, func(i, j int) bool {
		return procs[i].PID > procs[j].PID
	})

	for _, proc := range procs {
		err := KillProcess(proc.PID)
		if err != nil {
			// If the process already exited, still count it as handled.
			if err == syscall.ESRCH {
				continue
			}
			errors = append(errors, err)
			continue
		}
		killed++
	}

	return killed, errors
}

// KillOrphans kills all orphaned processes in a group, starting with child
// processes (higher PIDs first) to avoid orphaning.
func KillOrphans(orphans ProcGroup) (killed int, errors []error) {
	return KillGroup(orphans)
}
