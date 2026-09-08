package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var (
	publishAll  bool
	repoRootDir string
	noConfirm   bool
)

var publishCmd = &cobra.Command{
	Use:   "publish <tool-name>",
	Short: "Commit + push generated tool changes to GitHub (with safety confirmation)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		override := repoRootDir
		if override == "" {
			override = baseDir
		}
		root, err := workspaceRoot(override)
		if err != nil {
			return err
		}

		var targets []string
		if publishAll {
			entries, err := os.ReadDir(filepath.Join(root, "tools"))
			if err != nil {
				return err
			}
			for _, e := range entries {
				if e.IsDir() {
					targets = append(targets, e.Name())
				}
			}
		} else {
			if len(args) != 1 {
				return fmt.Errorf("provide a tool name or use --all")
			}
			targets = []string{args[0]}
		}

		// Ensure we build targets first.
		for _, t := range targets {
			if err := buildOne(root, t); err != nil {
				return err
			}
		}

		// Stage changes.
		if err := runIn(root, "git", "add", "."); err != nil {
			return err
		}

		// Nothing to commit?
		statusOut, _ := outputIn(root, "git", "status", "--porcelain")
		if len(statusOut) == 0 {
			fmt.Println("Nothing to publish (working tree clean).")
			return nil
		}

		if !noConfirm {
			fmt.Println("About to push changes to GitHub.")
			fmt.Println("If you want this fully automated, rerun with --yes.")
			fmt.Print("Type 'push' to confirm: ")
			var s string
			_, _ = fmt.Scanln(&s)
			if s != "push" {
				return fmt.Errorf("aborted")
			}
		}

		msg := fmt.Sprintf("Publish tools (%s)", time.Now().Format(time.RFC3339))
		_ = runIn(root, "git", "commit", "-m", msg)
		if err := runIn(root, "git", "push"); err != nil {
			return err
		}

		fmt.Println("Pushed to origin.")
		return nil
	},
}

func init() {
	publishCmd.Flags().BoolVar(&publishAll, "all", false, "Publish all tools")
	publishCmd.Flags().StringVar(&repoRootDir, "repo", "", "Repo root (overrides --root)")
	publishCmd.Flags().BoolVar(&noConfirm, "yes", false, "Do not prompt before pushing")
}

func runIn(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func outputIn(dir, name string, args ...string) ([]byte, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	return c.Output()
}
