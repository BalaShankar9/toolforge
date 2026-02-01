package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type NewToolParams struct {
	RootDir string
	Name    string
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9\-]{1,48}[a-z0-9]$`)

func NewTool(p NewToolParams) (string, error) {
	name := strings.ToLower(strings.TrimSpace(p.Name))
	if !validName.MatchString(name) {
		return "", errors.New("tool name must match: lowercase letters/digits with hyphens (2-50 chars)")
	}
	if p.RootDir == "" {
		return "", errors.New("root dir is required")
	}

	toolDir := filepath.Join(p.RootDir, "tools", name)
	if _, err := os.Stat(toolDir); err == nil {
		return "", fmt.Errorf("tool already exists: %s", toolDir)
	}

	// Folders
	for _, d := range []string{
		filepath.Join(toolDir, "cmd", name),
		filepath.Join(toolDir, "internal", "app"),
		filepath.Join(toolDir, "dist"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
	}

	modulePath := fmt.Sprintf("github.com/BalaShankar9/toolforge/tools/%s", name)

	files := map[string]string{
		filepath.Join(toolDir, "go.mod"):                      goMod(modulePath),
		filepath.Join(toolDir, "README.md"):                   readme(name),
		filepath.Join(toolDir, "cmd", name, "main.go"):        mainGo(name),
		filepath.Join(toolDir, "internal", "app", "model.go"): modelGo(name),
		filepath.Join(toolDir, ".gitignore"):                  gitignore(),
		filepath.Join(toolDir, "Makefile"):                    makefile(name),
		filepath.Join(toolDir, "LICENSE"):                     "MIT\n",
		filepath.Join(toolDir, "toolforge.json"):              fmt.Sprintf("{\n  \"name\": %q,\n  \"type\": \"tui\",\n  \"stack\": \"go+bubbletea\"\n}\n", name),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return "", err
		}
	}

	return toolDir, nil
}

func goMod(module string) string {
	return fmt.Sprintf("module %s\n\ngo 1.22\n\nrequire (\n\tgithub.com/charmbracelet/bubbletea v0.26.6\n\tgithub.com/charmbracelet/lipgloss v0.11.0\n)\n", module)
}

func gitignore() string {
	return "dist/\n.DS_Store\n"
}

func readme(name string) string {
	return fmt.Sprintf("# %s\n\nA local-first, defensive terminal UI tool.\n\n## Build\n\n```bash\nmake build\n```\n\n## Run\n\n```bash\n./dist/%s\n```\n", name, name)
}

func makefile(name string) string {
	return fmt.Sprintf("build:\n\tgo mod tidy\n\tGOOS=darwin GOARCH=arm64 go build -o dist/%s ./cmd/%s\n\nrun: build\n\t./dist/%s\n", name, name, name)
}

func mainGo(name string) string {
	return fmt.Sprintf("package main\n\nimport (\n\t\"log\"\n\n\ttea \"github.com/charmbracelet/bubbletea\"\n\t\"github.com/BalaShankar9/toolforge/tools/%s/internal/app\"\n)\n\nfunc main() {\n\tp := tea.NewProgram(app.New())\n\tif _, err := p.Run(); err != nil {\n\t\tlog.Fatal(err)\n\t}\n}\n", name)
}

func modelGo(name string) string {
	_ = name
	return `package app

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	cursor int
	items  []string
	out    string
	width  int
	height  int
}

func New() model {
	return model{
		items: []string{
			"Show macOS version",
			"Show Firewall status",
			"Show recent failed sudo attempts (best effort)",
			"Quit",
		},
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			choice := m.items[m.cursor]
			switch choice {
			case "Quit":
				return m, tea.Quit
			case "Show macOS version":
				m.out = run("sw_vers")
			case "Show Firewall status":
				// Read-only check
				m.out = run("/usr/libexec/ApplicationFirewall/socketfilterfw", "--getglobalstate")
			case "Show recent failed sudo attempts (best effort)":
				// Read-only: pulls from unified logs; may require permissions depending on system config.
				m.out = run("log", "show", "--style", "syslog", "--predicate", "eventMessage CONTAINS[c] \\\"incorrect password attempts\\\"", "--last", "1d")
			default:
				m.out = "(no action)"
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Security Toolkit (defensive)")

	list := strings.Builder{}
	for i, item := range m.items {
		cursor := "  "
		if m.cursor == i {
			cursor = "> "
		}
		list.WriteString(fmt.Sprintf("%s%s\n", cursor, item))
	}

	outStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	out := outStyle.Render(truncate(m.out, 1200))

	help := lipgloss.NewStyle().Faint(true).Render("↑/↓ (or j/k), enter, q")

	return fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n", title, list.String(), out, help)
}

func run(cmd string, args ...string) string {
	if runtime.GOOS != "darwin" {
		return "This tool is intended for macOS."
	}
	c := exec.Command(cmd, args...)
	b, err := c.CombinedOutput()
	if err != nil {
		return string(b) + "\n" + err.Error()
	}
	return string(b)
}

func truncate(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[:n]) + "\n…(truncated)"
}
`
}
