package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// dockerPSEntry represents a single line from `docker ps -a --format '{{json .}}'`.
type dockerPSEntry struct {
	ID     string `json:"ID"`
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	Status string `json:"Status"`
	State  string `json:"State"`
}

// ContainerStats holds parsed resource usage from `docker stats`.
type ContainerStats struct {
	CPU    float64
	Memory uint64
}

// dockerStatsEntry represents a single line from `docker stats --no-stream --format '{{json .}}'`.
type dockerStatsEntry struct {
	Container string `json:"Container"`
	CPUPerc   string `json:"CPUPerc"`
	MemUsage  string `json:"MemUsage"`
}

// isDockerAvailable checks if the docker CLI is installed and the daemon is reachable.
func isDockerAvailable() bool {
	cmd := exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// ScanContainers lists all Docker containers by shelling out to docker ps.
func ScanContainers() ([]Container, error) {
	if !isDockerAvailable() {
		return nil, nil
	}

	cmd := exec.Command("docker", "ps", "-a", "--format", "{{json .}}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Docker not running or other issue -- return empty, not error.
		return nil, nil
	}

	var containers []Container
	scanner := bufio.NewScanner(&stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var entry dockerPSEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		containers = append(containers, Container{
			ID:     entry.ID,
			Name:   entry.Names,
			Image:  entry.Image,
			Status: entry.Status,
			State:  entry.State,
		})
	}

	return containers, nil
}

// GetContainerStats runs docker stats to get CPU/memory for running containers.
func GetContainerStats() (map[string]ContainerStats, error) {
	if !isDockerAvailable() {
		return nil, nil
	}

	cmd := exec.Command("docker", "stats", "--no-stream", "--format", "{{json .}}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, nil
	}

	stats := make(map[string]ContainerStats)
	scanner := bufio.NewScanner(&stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var entry dockerStatsEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		cpu := parseCPUPercent(entry.CPUPerc)
		mem := parseMemoryUsage(entry.MemUsage)

		stats[entry.Container] = ContainerStats{
			CPU:    cpu,
			Memory: mem,
		}
	}

	return stats, nil
}

// ScanDocker combines ScanContainers and GetContainerStats to return
// fully populated Container structs with resource usage.
func ScanDocker() ([]Container, error) {
	containers, err := ScanContainers()
	if err != nil {
		return nil, err
	}
	if len(containers) == 0 {
		return containers, nil
	}

	stats, err := GetContainerStats()
	if err != nil {
		// Stats failed but we still have container list -- return without stats.
		return containers, nil
	}

	for i := range containers {
		if s, ok := stats[containers[i].ID]; ok {
			containers[i].CPU = s.CPU
			containers[i].Memory = s.Memory
		}
	}

	return containers, nil
}

// KillContainer stops a Docker container by ID.
func KillContainer(id string) error {
	cmd := exec.Command("docker", "stop", id)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker stop %s: %s: %w", id, strings.TrimSpace(string(output)), err)
	}
	return nil
}

// RemoveContainer removes a Docker container by ID.
func RemoveContainer(id string) error {
	cmd := exec.Command("docker", "rm", id)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker rm %s: %s: %w", id, strings.TrimSpace(string(output)), err)
	}
	return nil
}

// parseCPUPercent parses a string like "12.34%" into a float64 (12.34).
func parseCPUPercent(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "%")
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// parseMemoryUsage parses the memory portion from docker stats MemUsage field.
// The format is "used / limit" (e.g., "1.5GiB / 7.77GiB"). We extract the used part.
func parseMemoryUsage(s string) uint64 {
	parts := strings.SplitN(s, "/", 2)
	if len(parts) == 0 {
		return 0
	}
	return parseMemoryString(strings.TrimSpace(parts[0]))
}

// parseMemoryString converts Docker memory strings like "1.5GiB", "340MiB", "512KiB", "1024B"
// into bytes.
func parseMemoryString(s string) uint64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" || s == "0B" {
		return 0
	}

	multipliers := []struct {
		suffix string
		mult   float64
	}{
		{"GiB", 1024 * 1024 * 1024},
		{"MiB", 1024 * 1024},
		{"KiB", 1024},
		{"GB", 1000 * 1000 * 1000},
		{"MB", 1000 * 1000},
		{"KB", 1000},
		{"B", 1},
	}

	for _, m := range multipliers {
		if strings.HasSuffix(s, m.suffix) {
			numStr := strings.TrimSuffix(s, m.suffix)
			numStr = strings.TrimSpace(numStr)
			v, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0
			}
			return uint64(v * m.mult)
		}
	}

	return 0
}
