# Worktrees

hookset works in linked worktrees (`git worktree add`).

Hooks are stored in the repository's shared git config, so they run in every
worktree, while each worktree keeps its own index: staged files, stashing and
re-staging stay scoped to the worktree you commit from.

Two things to know:

- `hookset init` in any worktree updates the hooks for all of them, since they
  share one config.
- Parallel mode (`hookset exec-event`) reads `.hookset.toml` at run time, so the
  file must exist in the worktree you commit from (it does when it is
  committed).
