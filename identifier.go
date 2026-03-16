package main

import (
	"strings"
)

// IdentifyProcess analyzes the process name and cmdline to determine its
// ProcessType and a human-readable TypeLabel.
func IdentifyProcess(info *ProcInfo) {
	name := strings.ToLower(info.Name)
	cmd := strings.ToLower(info.Cmdline)

	// --- DevServer (check first, most specific) ---
	switch {
	case strings.Contains(cmd, "next dev"):
		info.Type = TypeDevServer
		info.TypeLabel = "Next.js dev server"
		return
	case strings.Contains(cmd, "next start"):
		info.Type = TypeDevServer
		info.TypeLabel = "Next.js production server"
		return
	case strings.Contains(cmd, "remix dev"):
		info.Type = TypeDevServer
		info.TypeLabel = "Remix dev server"
		return
	case strings.Contains(cmd, "astro dev"):
		info.Type = TypeDevServer
		info.TypeLabel = "Astro dev server"
		return
	case strings.Contains(cmd, "nuxt dev"):
		info.Type = TypeDevServer
		info.TypeLabel = "Nuxt dev server"
		return
	case strings.Contains(cmd, "webpack-dev-server") || strings.Contains(cmd, "webpack serve"):
		info.Type = TypeDevServer
		info.TypeLabel = "webpack dev server"
		return
	case strings.Contains(cmd, "vite"):
		info.Type = TypeDevServer
		info.TypeLabel = "Vite dev server"
		return
	case strings.Contains(cmd, "nodemon"):
		info.Type = TypeDevServer
		info.TypeLabel = "nodemon"
		return
	case strings.Contains(cmd, "live-server"):
		info.Type = TypeDevServer
		info.TypeLabel = "live-server"
		return
	case strings.Contains(cmd, "http-server"):
		info.Type = TypeDevServer
		info.TypeLabel = "http-server"
		return
	case name == "serve" || (strings.Contains(cmd, "serve") && strings.Contains(cmd, "node_modules/.bin/serve")):
		info.Type = TypeDevServer
		info.TypeLabel = "serve"
		return
	}

	// --- TypeScript compiler ---
	if name == "tsc" || strings.Contains(cmd, "tsc --watch") || strings.Contains(cmd, "tsc -w") {
		info.Type = TypeTypeScript
		if strings.Contains(cmd, "--watch") || strings.Contains(cmd, "-w") {
			info.TypeLabel = "TypeScript compiler (watch)"
		} else {
			info.TypeLabel = "TypeScript compiler"
		}
		return
	}
	if strings.Contains(cmd, "typescript") && !strings.Contains(cmd, "typescript-language-server") {
		info.Type = TypeTypeScript
		info.TypeLabel = "TypeScript compiler"
		return
	}

	// --- LSP (before bundler/watcher since tsserver contains "ts") ---
	switch {
	case strings.Contains(cmd, "tsserver"):
		info.Type = TypeLSP
		info.TypeLabel = "TypeScript language server"
		return
	case strings.Contains(cmd, "typescript-language-server"):
		info.Type = TypeLSP
		info.TypeLabel = "TypeScript language server"
		return
	case strings.Contains(cmd, "eslint_d"):
		info.Type = TypeLSP
		info.TypeLabel = "eslint daemon"
		return
	case strings.Contains(cmd, "prettier_d"):
		info.Type = TypeLSP
		info.TypeLabel = "prettier daemon"
		return
	case strings.Contains(cmd, "vscode") || strings.Contains(cmd, "code-server"):
		info.Type = TypeLSP
		info.TypeLabel = "VS Code process"
		return
	case strings.Contains(cmd, "copilot"):
		info.Type = TypeLSP
		info.TypeLabel = "GitHub Copilot"
		return
	}

	// --- Bundler ---
	switch {
	case strings.Contains(cmd, "esbuild"):
		info.Type = TypeBundler
		info.TypeLabel = "esbuild bundler"
		return
	case strings.Contains(cmd, "webpack") && !strings.Contains(cmd, "webpack-dev-server") && !strings.Contains(cmd, "webpack serve"):
		info.Type = TypeBundler
		info.TypeLabel = "webpack bundler"
		return
	case strings.Contains(cmd, "swc"):
		info.Type = TypeBundler
		info.TypeLabel = "SWC compiler"
		return
	case strings.Contains(cmd, "babel"):
		info.Type = TypeBundler
		info.TypeLabel = "Babel transpiler"
		return
	case strings.Contains(cmd, "rollup"):
		info.Type = TypeBundler
		info.TypeLabel = "Rollup bundler"
		return
	case strings.Contains(cmd, "parcel"):
		info.Type = TypeBundler
		info.TypeLabel = "Parcel bundler"
		return
	case strings.Contains(cmd, "turbopack") || strings.Contains(cmd, "turbo"):
		info.Type = TypeBundler
		info.TypeLabel = "Turbo bundler"
		return
	}

	// --- Watcher ---
	switch {
	case strings.Contains(cmd, "vitest"):
		info.Type = TypeWatcher
		info.TypeLabel = "Vitest test runner"
		return
	case strings.Contains(cmd, "jest"):
		info.Type = TypeWatcher
		info.TypeLabel = "Jest test runner"
		return
	case strings.Contains(cmd, "playwright"):
		info.Type = TypeWatcher
		info.TypeLabel = "Playwright test runner"
		return
	case strings.Contains(cmd, "cypress"):
		info.Type = TypeWatcher
		info.TypeLabel = "Cypress test runner"
		return
	case strings.Contains(cmd, "tsx watch"):
		info.Type = TypeWatcher
		info.TypeLabel = "tsx watch"
		return
	case strings.Contains(cmd, "chokidar"):
		info.Type = TypeWatcher
		info.TypeLabel = "chokidar file watcher"
		return
	case strings.Contains(cmd, "watch"):
		info.Type = TypeWatcher
		info.TypeLabel = "file watcher"
		return
	}

	// --- Package Manager ---
	if name == "pnpm" || name == "npm" || name == "yarn" || name == "bun" {
		if strings.Contains(cmd, "install") || strings.Contains(cmd, "run") ||
			strings.Contains(cmd, "exec") || strings.Contains(cmd, "dlx") {
			info.Type = TypePackageManager
			verb := "run"
			for _, v := range []string{"install", "exec", "dlx", "run"} {
				if strings.Contains(cmd, v) {
					verb = v
					break
				}
			}
			info.TypeLabel = name + " " + verb
			return
		}
	}

	// --- Docker ---
	if name == "docker" || name == "dockerd" || name == "containerd" ||
		strings.Contains(cmd, "docker compose") || strings.Contains(cmd, "docker-compose") {
		info.Type = TypeDocker
		if strings.Contains(cmd, "compose") {
			info.TypeLabel = "Docker Compose"
		} else {
			info.TypeLabel = "Docker"
		}
		return
	}

	// --- Go ---
	switch {
	case strings.Contains(cmd, "go run"):
		info.Type = TypeGo
		info.TypeLabel = "go run"
		return
	case strings.Contains(cmd, "go build"):
		info.Type = TypeGo
		info.TypeLabel = "go build"
		return
	case strings.Contains(cmd, "air") && (name == "air" || strings.Contains(cmd, "cosmtrek/air")):
		info.Type = TypeGo
		info.TypeLabel = "Air live reload"
		return
	case strings.Contains(cmd, "compiledaemon"):
		info.Type = TypeGo
		info.TypeLabel = "CompileDaemon"
		return
	case name == "go":
		info.Type = TypeGo
		info.TypeLabel = "Go process"
		return
	}

	// --- Python ---
	switch {
	case strings.Contains(cmd, "uvicorn"):
		info.Type = TypePython
		info.TypeLabel = "uvicorn server"
		return
	case strings.Contains(cmd, "gunicorn"):
		info.Type = TypePython
		info.TypeLabel = "gunicorn server"
		return
	case strings.Contains(cmd, "flask"):
		info.Type = TypePython
		info.TypeLabel = "Flask server"
		return
	case strings.Contains(cmd, "django"):
		info.Type = TypePython
		info.TypeLabel = "Django server"
		return
	case name == "python" || name == "python3" || name == "pip" || name == "pip3":
		info.Type = TypePython
		info.TypeLabel = "Python process"
		return
	}

	// --- Ruby ---
	switch {
	case strings.Contains(cmd, "rails"):
		info.Type = TypeRuby
		info.TypeLabel = "Rails server"
		return
	case name == "puma" || strings.Contains(cmd, "puma"):
		info.Type = TypeRuby
		info.TypeLabel = "Puma server"
		return
	case name == "sidekiq" || strings.Contains(cmd, "sidekiq"):
		info.Type = TypeRuby
		info.TypeLabel = "Sidekiq worker"
		return
	case name == "bundle" || strings.Contains(cmd, "bundle"):
		info.Type = TypeRuby
		info.TypeLabel = "Bundler"
		return
	case name == "ruby":
		info.Type = TypeRuby
		info.TypeLabel = "Ruby process"
		return
	}

	// --- Java ---
	switch {
	case name == "gradle" || strings.Contains(cmd, "gradle"):
		info.Type = TypeJava
		info.TypeLabel = "Gradle build"
		return
	case name == "mvn" || name == "maven" || strings.Contains(cmd, "maven"):
		info.Type = TypeJava
		info.TypeLabel = "Maven build"
		return
	case name == "java":
		info.Type = TypeJava
		info.TypeLabel = "Java process"
		return
	}

	// --- Node catch-all ---
	if name == "node" || strings.HasPrefix(cmd, "node ") {
		info.Type = TypeNode
		// Try to extract something useful from the cmdline.
		info.TypeLabel = labelForNodeProcess(cmd)
		return
	}

	// --- Dev tool catch-alls ---
	switch {
	case strings.Contains(cmd, "prisma"):
		info.Type = TypeNode
		info.TypeLabel = "Prisma"
		return
	case strings.Contains(cmd, "eslint"):
		info.Type = TypeNode
		info.TypeLabel = "ESLint"
		return
	case strings.Contains(cmd, "prettier"):
		info.Type = TypeNode
		info.TypeLabel = "Prettier"
		return
	case name == "tsx" || name == "ts-node" || name == "ts-node-esm" || name == "npx":
		info.Type = TypeNode
		info.TypeLabel = name + " process"
		return
	}

	info.Type = TypeUnknown
	info.TypeLabel = "unknown"
}

// labelForNodeProcess tries to extract a meaningful label from a node cmdline.
func labelForNodeProcess(cmd string) string {
	// Look for recognizable scripts/tools in the cmdline.
	markers := []struct {
		substr string
		label  string
	}{
		{"next", "Next.js"},
		{"prisma", "Prisma"},
		{"eslint", "ESLint"},
		{"prettier", "Prettier"},
		{"jest", "Jest"},
		{"vitest", "Vitest"},
	}
	for _, m := range markers {
		if strings.Contains(cmd, m.substr) {
			return m.label + " (node)"
		}
	}
	return "Node.js process"
}
