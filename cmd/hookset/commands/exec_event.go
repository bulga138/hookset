package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bulga138/hookset/internal/git"
	"github.com/bulga138/hookset/internal/gitconfig"
	"github.com/bulga138/hookset/internal/manifest"
	"github.com/bulga138/hookset/internal/orchestrator"
	"github.com/spf13/cobra"
)

var (
	execEventDispatcher bool
)

var execEventCmd = &cobra.Command{
	Use:   "exec-event <event> [-- <git-args>...]",
	Short: "Run every hook for an event (called by git, not directly by users)",
	Long: `Per-event entry point for parallel mode. hookset init installs a single
git hook per event that calls this command instead of one hookset exec call
per entry.

It reads .hookset.toml, filters entries for <event>, applies HOOKSET_SKIP /
HOOKSET_ONLY, and runs the hooks concurrently when parallel mode is active
(output is buffered and flushed in definition order). Without parallel mode it
runs the hooks serially. Passthrough hooks always run serially because git's
positional arguments cannot be shared between processes.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		os.Exit(runEventHooks(args[0], args[1:]))
		return nil
	},
}

// runEventHooks runs all manifest hooks for event and returns an exit code.
func runEventHooks(event string, gitArgs []string) int {
	if os.Getenv("HOOKSET") == "0" {
		fmt.Println("[hookset] All hooks disabled (HOOKSET=0)")
		return 0
	}
	if os.Getenv("HOOKSET_SKIP_IN_CI") == "1" && isCI() {
		fmt.Println("[hookset] Skipping hooks in CI (HOOKSET_SKIP_IN_CI=1)")
		return 0
	}

	root, err := git.RepoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "[hookset] exec-event: not inside a git repository")
		return 1
	}

	// Invoked by the global dispatcher: a repo-local installation wins, so
	// hooks never run twice.
	if execEventDispatcher && hasLocalHooksetHook(event) {
		return 0
	}

	tomlPath := filepath.Join(root, manifest.Filename)
	if _, err := os.Stat(tomlPath); os.IsNotExist(err) {
		// No manifest in this repo (global dispatcher fires everywhere).
		return 0
	}
	mf, entries, err := manifest.ReadFile(tomlPath, manifest.ReadOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "[hookset] exec-event: %v\n", err)
		return 1
	}

	var selected []manifest.Entry
	for _, e := range entries {
		if e.Event == event && envAllowsHook(e.Name) {
			selected = append(selected, e)
		}
	}
	if len(selected) == 0 {
		return 0
	}

	parallel := orchestrator.IsEnabled(mf.Hookset.Experimental)
	if parallel {
		fmt.Fprintln(os.Stderr, orchestrator.AlphaBanner)
		if err := orchestrator.ValidateEntries(selected); err != nil {
			fmt.Fprintf(os.Stderr, "[hookset] %v\n", err)
			return 1
		}
	}

	// Passthrough hooks receive git positional args that cannot be shared
	// between processes, so they run serially even in parallel mode.
	if !parallel || hasPassthrough(selected) {
		worst := 0
		for _, e := range selected {
			code := orchestrator.FlushResults(orchestrator.Run(orchestrator.Options{
				Event:   event,
				Entries: []manifest.Entry{e},
				Verbose: verbose,
				Args:    gitArgs,
			}), os.Stdout)
			if code != 0 && code > worst {
				worst = code
			}
		}
		return worst
	}

	return orchestrator.FlushResults(orchestrator.Run(orchestrator.Options{
		Event:   event,
		Entries: selected,
		Verbose: verbose,
		Args:    gitArgs,
	}), os.Stdout)
}

// hasPassthrough reports whether any entry needs git's positional args.
func hasPassthrough(entries []manifest.Entry) bool {
	for _, e := range entries {
		if e.Passthrough || passthroughEvents[e.Event] {
			return true
		}
	}
	return false
}

// hasLocalHooksetHook reports whether the repo has hookset hooks for event in
// its local git config (per-entry or coordinator), so the global dispatcher
// must step aside.
func hasLocalHooksetHook(event string) bool {
	hooks, err := gitconfig.GetHooks(event, git.ScopeLocal)
	if err != nil {
		return false
	}
	for _, h := range hooks {
		if strings.Contains(h.Command, "hookset exec") {
			return true
		}
	}
	return false
}

// envAllowsHook applies the HOOKSET_ONLY / HOOKSET_SKIP filters to a hook name.
func envAllowsHook(name string) bool {
	if only := os.Getenv("HOOKSET_ONLY"); only != "" {
		found := false
		for _, n := range strings.Split(only, ",") {
			if strings.TrimSpace(n) == name {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, n := range strings.Split(os.Getenv("HOOKSET_SKIP"), ",") {
		if strings.TrimSpace(n) == name {
			return false
		}
	}
	return true
}

func init() {
	execEventCmd.Flags().BoolVar(&execEventDispatcher, "dispatcher", false,
		"internal: invoked by the global dispatcher")
	_ = execEventCmd.Flags().MarkHidden("dispatcher")
	rootCmd.AddCommand(execEventCmd)
}
