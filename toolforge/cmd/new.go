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
		root, err := workspaceRoot(baseDir)
		if err != nil {
			return err
		}
		out, err := scaffold.NewTool(scaffold.NewToolParams{
			RootDir: root,
			Name:    name,
		})
		if err != nil {
			return err
		}
		fmt.Printf("Created: %s\n", out)
		fmt.Printf("Next: toolforge build %s --root %q\n", name, root)
		return nil
	},
}
