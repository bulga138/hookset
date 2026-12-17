package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestHash(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".hookset.toml")

	if err := os.WriteFile(p, []byte("[[hooks]]\nname = \"a\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	h1 := manifestHash(p)
	if h1 == "" {
		t.Fatal("manifestHash() = empty for an existing file")
	}

	if err := os.WriteFile(p, []byte("[[hooks]]\nname = \"b\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if h2 := manifestHash(p); h2 == h1 {
		t.Error("manifestHash() did not change after the manifest changed")
	}

	if got := manifestHash(filepath.Join(dir, "missing.toml")); got != "" {
		t.Errorf("manifestHash(missing) = %q, want empty", got)
	}
}
