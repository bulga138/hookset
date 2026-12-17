package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bulga138/hookset/internal/git"
	"github.com/bulga138/hookset/internal/gitconfig"
)

// useTempDir chdirs into dir for the duration of the test.
func useTempDir(t *testing.T, dir string) {
	t.Helper()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })
}

func TestRunEventExecutesHook(t *testing.T) {
	if err := git.CheckMinVersion(2, 54); err != nil {
		t.Skip("git >= 2.54 required")
	}
	dir := t.TempDir()
	useTempDir(t, dir)
	if r := git.Run("init", "-q"); !r.OK {
		t.Fatalf("git init: %s", r.Stderr)
	}

	h := gitconfig.Hook{
		Name:    "smoke",
		Event:   "pre-commit",
		Command: "echo hi > ran.txt",
		Enabled: true,
	}
	if err := gitconfig.AddHook(h, git.ScopeLocal); err != nil {
		t.Fatalf("AddHook: %v", err)
	}

	if err := runEvent("pre-commit"); err != nil {
		t.Fatalf("runEvent: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran.txt")); err != nil {
		t.Fatalf("hook did not run: %v", err)
	}
}

func TestRunEventNoHooks(t *testing.T) {
	if err := git.CheckMinVersion(2, 54); err != nil {
		t.Skip("git >= 2.54 required")
	}
	dir := t.TempDir()
	useTempDir(t, dir)
	if r := git.Run("init", "-q"); !r.OK {
		t.Fatalf("git init: %s", r.Stderr)
	}
	if err := runEvent("pre-commit"); err != nil {
		t.Fatalf("runEvent with no hooks: %v", err)
	}
}
