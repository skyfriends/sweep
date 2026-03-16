package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

// version is set at build time via ldflags.
var version = "dev"

func main() {
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--help", "-h":
			fmt.Println("Sweep - find and kill forgotten dev processes")
			fmt.Println()
			fmt.Println("Usage: sweep [options]")
			fmt.Println()
			fmt.Println("Options:")
			fmt.Println("  -h, --help       Show this help message")
			fmt.Println("  -v, --version    Show version")
			fmt.Println("  --mcp, mcp       Start as an MCP server (stdio transport)")
			fmt.Println()
			fmt.Println("Controls:")
			fmt.Println("  j/k              Navigate up/down")
			fmt.Println("  enter/space      Expand/collapse group")
			fmt.Println("  x                Kill selected process")
			fmt.Println("  K                Kill entire group")
			fmt.Println("  r                Refresh scan")
			fmt.Println("  q                Quit")
			os.Exit(0)
		case "--version", "-v":
			fmt.Printf("sweep %s\n", version)
			os.Exit(0)
		case "--mcp", "mcp":
			if err := runMCPServer(); err != nil {
				fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
