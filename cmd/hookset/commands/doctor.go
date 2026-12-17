package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bulga138/hookset/internal/git"
	"github.com/bulga138/hookset/internal/gitconfig"
	"github.com/bulga138/hookset/internal/manifest"
	"github.com/spf13/cobra"
)

var (
	doctorStrict bool
	doctorJSON   bool
)

// checkResult is one doctor check, also used as the --json element shape.
type checkResult struct {
	Check   string `json:"check"`
	Status  string `json:"status"` // ok, warn, error
	Message string `json:"message"`
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose the hookset installation",
	Long: `Runs a series of checks and reports any problems with the hookset setup.

Exits 1 on errors, or on warnings when --strict is set.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		os.Exit(runDoctor(doctorJSON, doctorStrict))
		return nil
	},
}

func runDoctor(asJSON, strict bool) int {
	var results []checkResult
	add := func(status, name, format string, a ...any) {
		results = append(results, checkResult{Check: name, Status: status, Message: fmt.Sprintf(format, a...)})
	}

	root, rootErr := git.RepoRoot()
	var entries []manifest.Entry
	manifestPath := ""
	manifestExists := false

	// git-version
	if v := git.Version(); v == "" {
		add("error", "git-version", "git not found")
	} else if err := git.CheckMinVersion(2, 9); err != nil {
		add("error", "git-version", "%s (hook.* config needs git >= 2.9)", v)
	} else {
		add("ok", "git-version", "%s", v)
	}

	// binary-on-path
	if onPath, err := exec.LookPath("hookset"); err != nil {
		add("error", "binary-on-path", "hookset not found on PATH")
	} else if self, err := os.Executable(); err == nil {
		selfInfo, e1 := os.Stat(self)
		pathInfo, e2 := os.Stat(onPath)
		if e1 == nil && e2 == nil && os.SameFile(selfInfo, pathInfo) {
			add("ok", "binary-on-path", "%s", onPath)
		} else {
			add("warn", "binary-on-path", "%s does not resolve to this executable (%s)", onPath, self)
		}
	} else {
		add("ok", "binary-on-path", "%s", onPath)
	}

	// manifest-exists
	if rootErr != nil {
		add("error", "manifest-exists", "not inside a git repository")
	} else {
		manifestPath = filepath.Join(root, manifest.Filename)
		if _, err := os.Stat(manifestPath); err != nil {
			add("warn", "manifest-exists", "%s not found - run: hookset init", manifestPath)
		} else {
			manifestExists = true
			add("ok", "manifest-exists", "%s", manifestPath)
		}
	}

	// manifest-valid
	if !manifestExists {
		add("warn", "manifest-valid", "no manifest to validate")
	} else if _, parsed, err := manifest.ReadFile(manifestPath, manifest.ReadOptions{}); err != nil {
		add("error", "manifest-valid", "%v", err)
	} else {
		entries = parsed
		add("ok", "manifest-valid", "%d hook(s) defined", len(entries))
	}

	// hooks-installed
	if rootErr != nil {
		add("warn", "hooks-installed", "not inside a git repository")
	} else {
		var missing []string
		for _, e := range entries {
			if _, err := gitconfig.GetHook(e.Name, git.ScopeLocal); err != nil {
				missing = append(missing, e.Name)
			}
		}
		if len(missing) > 0 {
			add("warn", "hooks-installed", "manifest hooks not in git config: %s - run: hookset init", strings.Join(missing, ", "))
		} else {
			add("ok", "hooks-installed", "all %d manifest hook(s) installed", len(entries))
		}
	}

	// core-hooks-path
	if r := git.Run("config", "--get", "core.hooksPath"); r.OK && r.Stdout != "" {
		add("warn", "core-hooks-path", "core.hooksPath is set to %s - it bypasses hook.* config", r.Stdout)
	} else {
		add("ok", "core-hooks-path", "core.hooksPath not set")
	}

	// stale-hook-files
	if rootErr != nil {
		add("warn", "stale-hook-files", "not inside a git repository")
	} else if dir := hooksDir(root); dir != "" {
		if stale := staleHooks(dir); len(stale) > 0 {
			add("warn", "stale-hook-files", "%s has conflicting executables: %s", dir, strings.Join(stale, ", "))
		} else {
			add("ok", "stale-hook-files", "%s has no conflicting executables", dir)
		}
	} else {
		add("warn", "stale-hook-files", "could not locate the hooks directory")
	}

	// sibling-tools
	pkgDir := "."
	if rootErr == nil {
		pkgDir = root
	}
	if stale := competingHookTools(filepath.Join(pkgDir, "package.json")); len(stale) > 0 {
		add("warn", "sibling-tools", "competing hook tools in package.json: %s", strings.Join(stale, ", "))
	} else {
		add("ok", "sibling-tools", "no competing hook tools found in package.json")
	}

	errors, warnings := 0, 0
	for _, r := range results {
		switch r.Status {
		case "error":
			errors++
		case "warn":
			warnings++
		}
	}

	if asJSON {
		out, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(out))
	} else {
		for _, r := range results {
			symbol := "✓"
			switch r.Status {
			case "warn":
				symbol = "⚠"
			case "error":
				symbol = "✗"
			}
			fmt.Printf("  %s  %-25s%s\n", symbol, r.Check, r.Message)
		}
	}

	if errors > 0 || (strict && warnings > 0) {
		return 1
	}
	return 0
}

// hooksDir returns the effective hooks directory for the repository.
func hooksDir(root string) string {
	r := git.Run("rev-parse", "--git-path", "hooks")
	if !r.OK {
		return ""
	}
	dir := r.Stdout
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir
}

// staleHooks lists non-sample files in the hooks directory, which are
// typically leftover hook scripts installed by other tools.
func staleHooks(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var stale []string
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".sample") {
			continue
		}
		stale = append(stale, e.Name())
	}
	return stale
}

// competingHookTools reports other hook managers configured in package.json.
func competingHookTools(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Scripts         map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}

	known := []string{"husky", "lefthook", "lint-staged", "simple-git-hooks", "pre-commit"}
	var found []string
	for _, tool := range known {
		if _, ok := pkg.Dependencies[tool]; ok {
			found = append(found, tool)
		} else if _, ok := pkg.DevDependencies[tool]; ok {
			found = append(found, tool)
		}
	}
	if strings.Contains(pkg.Scripts["prepare"], "husky") {
		found = append(found, "husky (prepare script)")
	}
	return found
}

func init() {
	doctorCmd.Flags().BoolVar(&doctorStrict, "strict", false,
		"Exit 1 on any warning (useful in CI)")
	doctorCmd.Flags().BoolVar(&doctorJSON, "json", false,
		"Output results as a JSON array")
	rootCmd.AddCommand(doctorCmd)
}
