package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceRootFromNestedCheckout(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "toolforge", "cmd")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "toolforge", "go.mod"), []byte("module example.test/toolforge\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := workspaceRoot("")
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
	got, err = workspaceRoot("../alternate")
	want, _ = filepath.Abs("../alternate")
	if err != nil || got != want {
		t.Fatalf("override got %q, %v; want %q", got, err, want)
	}
}

func TestWorkspaceRootOutsideCheckout(t *testing.T) {
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	want, _ := os.Getwd()
	got, err := workspaceRoot("")
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestBuildRejectsPathNamesBeforeExecuting(t *testing.T) {
	for _, name := range []string{"../escape", "/tmp/escape", "tools/escape", "", "UPPER"} {
		if err := buildOne(t.TempDir(), name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if err := validateToolName("demo-tool-1"); err != nil {
		t.Fatal(err)
	}
}
