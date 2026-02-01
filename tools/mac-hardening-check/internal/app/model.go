package app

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
