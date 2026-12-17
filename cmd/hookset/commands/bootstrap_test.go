package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bulga138/hookset/internal/git"
)

func TestDetectTemplate(t *testing.T) {
	tests := []struct {
		file string
		want string
	}{
		{"go.mod", "go"},
		{"pyproject.toml", "python"},
		{"package.json", "typescript"},
		{"Cargo.toml", "rust"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tt.file), nil, 0644); err != nil {
				t.Fatal(err)
			}
			if got := detectTemplate(dir); got != tt.want {
				t.Errorf("detectTemplate() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("nothing detected falls back to minimal", func(t *testing.T) {
		if got := detectTemplate(t.TempDir()); got != "minimal" {
			t.Errorf("detectTemplate() = %q, want minimal", got)
		}
	})
}

func TestRunBootstrapRefusesExistingManifest(t *testing.T) {
	if err := git.CheckMinVersion(2, 54); err != nil {
		t.Skip("git >= 2.54 required")
	}
	dir := t.TempDir()
	useTempDir(t, dir)
	if r := git.Run("init", "-q"); !r.OK {
		t.Fatalf("git init: %s", r.Stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, ".hookset.toml"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	err := runBootstrap()
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("runBootstrap() = %v, want an 'already exists' error", err)
	}
}
