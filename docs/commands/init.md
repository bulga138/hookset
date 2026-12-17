# init

Read `.hookset.toml` and write hook entries into local git config.

## Synopsis

```
hookset init [flags]
```

## Description

`hookset init` reads `.hookset.toml` from the repository root, resolves any `include` directives, and writes each hook as a native `[hook "name"]` entry in `.git/config`.

Each written command is a self-checking one-liner: if hookset is not installed the commit will fail with a clear installation message rather than a cryptic "command not found" error.

Running `hookset init` multiple times is safe — it removes and rewrites each hook entry (idempotent). With an existing `.hookset.toml` it syncs non-interactively by default, so after editing the manifest just run `hookset init` again; pass `--interactive` to open the TUI instead.

### Global dispatcher

`hookset init --global` installs one `[hook "hookset-<event>"]` entry per git event into `~/.gitconfig` instead of the repository config. Every repository on the machine then runs its own `.hookset.toml` hooks automatically — no per-clone setup. Repositories without a manifest are a silent no-op, and repositories with their own hookset installation are left alone (no double execution). Remove it with `hookset init --global --uninstall`.

## Flags

| Flag | Description |
|------|-------------|
| `--strict` | Treat missing include files as fatal errors |
| `--dry-run` | Show what would be installed without modifying config |
| `--interactive` | Force TUI selection mode |
| `--no-interactive` | Skip TUI and install all hooks non-interactively |
| `--uninstall` | Remove all hookset-managed hooks from git config |
| `--global` | Install a global dispatcher in `~/.gitconfig` instead of repo hooks (combine with `--dry-run` or `--uninstall`) |

## Examples

```bash
# Standard install
hookset init

# Show what would happen
hookset init --dry-run

# Strict mode (fails on missing includes)
hookset init --strict

# Remove all hooks
hookset init --uninstall

# Non-interactive (for CI)
hookset init --no-interactive
```

## Output

```
[hookset] Processing 3 hook(es)
  ✓ Installed: eslint
  ✓ Installed: prettier
  ✓ Installed: test
[hookset] Done. Verify with: hookset list
```