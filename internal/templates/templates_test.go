package templates

import (
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/bulga138/hookset/internal/manifest"
)

func TestGenerateValidTOML(t *testing.T) {
	out, err := Generate([]string{"go"})
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Hooks []manifest.Entry `toml:"hooks"`
	}
	if _, err := toml.Decode(out, &doc); err != nil {
		t.Fatalf("generated TOML is invalid: %v\n%s", err, out)
	}
	if len(doc.Hooks) != len(goHooksList) {
		t.Errorf("got %d hooks, want %d", len(doc.Hooks), len(goHooksList))
	}
	// Optional fields must survive the round-trip.
	for _, h := range doc.Hooks {
		if h.Name == "commitlint" && !h.Passthrough {
			t.Errorf("commitlint hook lost its passthrough flag:\n%s", out)
		}
	}
}
