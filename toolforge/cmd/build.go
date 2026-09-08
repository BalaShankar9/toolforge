package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build <tool-name>|--all",
	Short: "Build one tool (or all tools) into its dist/ folder",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := workspaceRoot(baseDir)
		if err != nil {
			return err
		}
		all, _ := cmd.Flags().GetBool("all")
		if all {
			toolsDir := filepath.Join(root, "tools")
			entries, err := os.ReadDir(toolsDir)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				if err := buildOne(root, e.Name()); err != nil {
					return err
				}
			}
			return nil
		}

		if len(args) != 1 {
			return fmt.Errorf("provide a tool name or use --all")
		}
		return buildOne(root, args[0])
	},
}

func init() {
	buildCmd.Flags().Bool("all", false, "Build all tools")
}

func buildOne(root, name string) error {
	if err := validateToolName(name); err != nil {
		return err
	}
	toolDir := filepath.Join(root, "tools", name)
	cmds := []*exec.Cmd{
		exec.Command("go", "mod", "tidy"),
		exec.Command("go", "build", "-o", filepath.Join("dist", name), "./cmd/"+name),
	}
	for _, c := range cmds {
		c.Dir = toolDir
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	fmt.Printf("Built: %s\n", filepath.Join(toolDir, "dist", name))
	return nil
}
