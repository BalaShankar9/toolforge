package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "toolforge",
	Short: "ToolForge: generate and build terminal TUI tools (defensive/security-focused by default)",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&baseDir, "root", "", "Workspace root (default: enclosing ToolForge checkout or current directory)")
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(ideasCmd)
	rootCmd.AddCommand(publishCmd)
}
