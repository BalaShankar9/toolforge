package cmd

import (
	"fmt"

	"github.com/BalaShankar9/toolforge/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	baseDir string
)

var newCmd = &cobra.Command{
	Use:   "new <tool-name>",
	Short: "Scaffold a new Bubble Tea TUI tool",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		out, err := scaffold.NewTool(scaffold.NewToolParams{
			RootDir: baseDir,
			Name:    name,
		})
		if err != nil {
			return err
		}
		fmt.Printf("Created: %s\n", out)
		fmt.Printf("Next: toolforge build %s\n", name)
		return nil
	},
}

func init() {
	newCmd.Flags().StringVar(&baseDir, "root", "/Users/balabollineni/ToolForge", "Root folder to store generated tools")
}
