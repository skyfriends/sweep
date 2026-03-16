package main

import "time"

// ProcessType identifies what kind of developer process this is.
type ProcessType int

const (
	TypeNode ProcessType = iota
	TypeTypeScript
	TypeBundler
	TypeDevServer
	TypeWatcher
	TypePackageManager
	TypeLSP
	TypeDocker
	TypeGo
	TypePython
	TypeRuby
	TypeJava
	TypeUnknown
)

func (t ProcessType) String() string {
	switch t {
	case TypeNode:
		return "node"
	case TypeTypeScript:
		return "tsc"
	case TypeBundler:
		return "bundler"
	case TypeDevServer:
		return "dev server"
	case TypeWatcher:
		return "watcher"
	case TypePackageManager:
		return "pkg mgr"
	case TypeLSP:
		return "lsp"
	case TypeDocker:
		return "docker"
	case TypeGo:
		return "go"
	case TypePython:
		return "python"
	case TypeRuby:
		return "ruby"
	case TypeJava:
		return "java"
	default:
		return "unknown"
	}
}

func (t ProcessType) Color() string {
	switch t {
	case TypeNode, TypeTypeScript:
		return "#68D391"
	case TypeBundler:
		return "#F6AD55"
	case TypeDevServer:
		return "#63B3ED"
	case TypeWatcher:
		return "#B794F4"
	case TypePackageManager:
		return "#FC8181"
	case TypeLSP:
		return "#76E4F7"
	case TypeDocker:
		return "#4299E1"
	case TypeGo:
		return "#4FD1C5"
	case TypePython:
		return "#F6E05E"
	default:
		return "#A0AEC0"
	}
}

// ProcInfo holds information about a single running process.
type ProcInfo struct {
	PID        int32
	PPID       int32
	Name       string
	Cmdline    string
	Cwd        string
	CPUPercent float64
	MemRSS     uint64 // bytes
	MemPercent float64
	StartTime  time.Time
	Type       ProcessType
	TypeLabel  string
}

// ProcGroup is a collection of processes sharing the same project root.
type ProcGroup struct {
	Name     string
	Path     string
	Procs    []ProcInfo
	TotalCPU float64
	TotalMem uint64
	Expanded bool
	Selected bool
}

// Container holds Docker container information.
type Container struct {
	ID     string
	Name   string
	Image  string
	Status string
	State  string
	CPU    float64
	Memory uint64
}

// ScanResult holds the complete scan output.
type ScanResult struct {
	Groups     []ProcGroup
	Orphans    ProcGroup
	Containers []Container
	TotalCPU   float64
	TotalMem   uint64
	ScannedAt  time.Time
}
