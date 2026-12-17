package commands

import (
	"strings"
	"testing"

	"github.com/bulga138/hookset/internal/git"
	"github.com/bulga138/hookset/internal/gitconfig"
	"github.com/bulga138/hookset/internal/manifest"
)

func TestEnvAllowsHook(t *testing.T) {
	tests := []struct {
		label string
		only  string
		skip  string
		want  bool
	}{
		{label: "no filters", want: true},
		{label: "only matches", only: "lint, test", want: true},
		{label: "only does not match", only: "test", want: false},
		{label: "skip matches", skip: "lint,test", want: false},
		{label: "skip does not match", skip: "other", want: true},
		{label: "only wins over unrelated skip", only: "lint", skip: "other", want: true},
		{label: "skip wins over only", only: "lint", skip: "lint", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			t.Setenv("HOOKSET_ONLY", tt.only)
			t.Setenv("HOOKSET_SKIP", tt.skip)
			if got := envAllowsHook("lint"); got != tt.want {
				t.Errorf("envAllowsHook(\"lint\") = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHasPassthrough(t *testing.T) {
	tests := []struct {
		name    string
		entries []manifest.Entry
		want    bool
	}{
		{
			name:    "plain pre-commit",
			entries: []manifest.Entry{{Name: "a", Event: "pre-commit"}},
			want:    false,
		},
		{
			name:    "entry flagged passthrough",
			entries: []manifest.Entry{{Name: "a", Event: "pre-commit", Passthrough: true}},
			want:    true,
		},
		{
			name:    "arg-style event",
			entries: []manifest.Entry{{Name: "a", Event: "commit-msg"}},
			want:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasPassthrough(tt.entries); got != tt.want {
				t.Errorf("hasPassthrough() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunEventHooksKillSwitch(t *testing.T) {
	t.Setenv("HOOKSET", "0")
	if code := runEventHooks("pre-commit", nil); code != 0 {
		t.Errorf("HOOKSET=0 returned %d, want 0", code)
	}
}

func TestBuildGlobalDispatcherCommand(t *testing.T) {
	cmdStr := buildGlobalDispatcherCommand("pre-commit")
	if !strings.Contains(cmdStr, "exec-event --dispatcher pre-commit") {
		t.Errorf("dispatcher command %q does not mark itself with --dispatcher", cmdStr)
	}
	if !strings.Contains(cmdStr, "$@") {
		t.Errorf("dispatcher command %q does not forward git args", cmdStr)
	}
}

func TestHasLocalHooksetHook(t *testing.T) {
	if err := git.CheckMinVersion(2, 54); err != nil {
		t.Skip("git >= 2.54 required")
	}
	dir := t.TempDir()
	useTempDir(t, dir)
	if r := git.Run("init", "-q"); !r.OK {
		t.Fatalf("git init: %s", r.Stderr)
	}

	if hasLocalHooksetHook("pre-commit") {
		t.Error("empty repo reported local hookset hooks")
	}

	h := gitconfig.Hook{
		Name:    "x",
		Event:   "pre-commit",
		Command: "hookset exec --name x -- sh -c 'true'",
		Enabled: true,
	}
	if err := gitconfig.AddHook(h, git.ScopeLocal); err != nil {
		t.Fatalf("AddHook: %v", err)
	}
	if !hasLocalHooksetHook("pre-commit") {
		t.Error("installed hook not detected")
	}
	if hasLocalHooksetHook("pre-push") {
		t.Error("hook detected for the wrong event")
	}
}
