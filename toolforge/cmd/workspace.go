package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var toolNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$`)

func validateToolName(name string) error {
	if !toolNamePattern.MatchString(name) {
		return fmt.Errorf("tool name must use lowercase letters, digits and hyphens (3-50 characters)")
	}
	return nil
}

func workspaceRoot(override string) (string, error) {
	if override != "" {
		return filepath.Abs(override)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	// Recognise this checkout from the root or any of its subdirectories.
	for dir := cwd; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(filepath.Join(dir, "toolforge", "go.mod")); err == nil && !info.IsDir() {
			return dir, nil
		}
		if parent := filepath.Dir(dir); parent == dir {
			break
		}
	}
	return cwd, nil
}
