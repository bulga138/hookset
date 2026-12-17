package commands

import (
	"fmt"

	"github.com/bulga138/hookset/internal/git"
	"github.com/bulga138/hookset/internal/gitconfig"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <event>",
	Short: "Run all hooks for a git event without committing",
	Long: `Runs every hook registered for <event> exactly as git would, without
requiring a real commit, push or rebase.

Hooks are read from git config, so this exercises the same wrapper commands
(staging engine, stash/restage cycle, token expansion, kill-switch env vars)
that git invokes. It does not set the full git hook environment
(GIT_AUTHOR_NAME, GIT_DIR, ...) and does not provide the commit message file
for commit-msg hooks.

Examples:
  hookset run pre-commit
  hookset run pre-push`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runEvent(args[0])
	},
}

func runEvent(event string) error {
	if _, err := git.RepoRoot(); err != nil {
		return fmt.Errorf("not inside a git repository")
	}

	hooks, err := gitconfig.GetHooks(event, git.ScopeLocal)
	if err != nil {
		return err
	}

	count := 0
	for _, h := range hooks {
		if h.Enabled {
			count++
		}
	}
	if count == 0 {
		fmt.Printf("[hookset] No hooks configured for %s\n", event)
		return nil
	}

	fmt.Printf("[hookset] Running %d hook(s) for %s\n", count, event)
	// Let git execute the hooks: it provides the same shell environment as a
	// real hook run, which matters on Windows where sh is not on PATH.
	if err := git.RunInherit("hook", "run", event); err != nil {
		return fmt.Errorf("%s hook failed: %w", event, err)
	}
	fmt.Println("[hookset] All hooks passed")
	return nil
}

func init() {
	rootCmd.AddCommand(runCmd)
}
