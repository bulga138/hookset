package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompetingHookTools(t *testing.T) {
	t.Run("no package.json", func(t *testing.T) {
		if got := competingHookTools(filepath.Join(t.TempDir(), "package.json")); got != nil {
			t.Errorf("competingHookTools() = %v, want nil", got)
		}
	})

	t.Run("clean package.json", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "package.json")
		if err := os.WriteFile(p, []byte(`{"dependencies":{"react":"^19"},"scripts":{"build":"tsc"}}`), 0644); err != nil {
			t.Fatal(err)
		}
		if got := competingHookTools(p); len(got) != 0 {
			t.Errorf("competingHookTools() = %v, want none", got)
		}
	})

	t.Run("detects tools and prepare script", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "package.json")
		content := `{
			"dependencies": {"lefthook": "^1"},
			"devDependencies": {"husky": "^9", "lint-staged": "^15"},
			"scripts": {"prepare": "husky"}
		}`
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		got := competingHookTools(p)
		want := map[string]bool{"husky": true, "lefthook": true, "lint-staged": true, "husky (prepare script)": true}
		if len(got) != len(want) {
			t.Fatalf("competingHookTools() = %v, want %d entries", got, len(want))
		}
		for _, tool := range got {
			if !want[tool] {
				t.Errorf("unexpected tool %q", tool)
			}
		}
	})
}
