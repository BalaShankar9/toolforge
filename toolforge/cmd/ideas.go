package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var ideasCmd = &cobra.Command{
	Use:   "ideas",
	Short: "Print defensive/security-focused TUI tool ideas (non-exploit)",
	Run: func(cmd *cobra.Command, args []string) {
		// NOTE: We intentionally avoid offensive/exploitation tooling.
		ideas := []string{
			"mac-hardening-check: CIS-ish checklist viewer + local checks (Firewall, FileVault, SIP, Gatekeeper)",
			"brew-vuln-audit: list brew packages + show known CVEs via OSV API (read-only report)",
			"ssh-config-auditor: parse ~/.ssh/config + flag risky options + suggest safer defaults",
			"secrets-sentinel: scan a folder for obvious secrets patterns before git commits (preflight)",
			"logwatch-lite: TUI for filtering unified logs by keywords/time windows (incident triage)",
			"tls-checker: given a hostname, test TLS versions/ciphers and show a compliance summary (no exploits)",
		}
		for i, idea := range ideas {
			fmt.Printf("%d) %s\n", i+1, idea)
		}
	},
}
