package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Mscotello/forge/internal/config"
	"github.com/Mscotello/forge/internal/fileutil"
	"github.com/Mscotello/forge/internal/git"
	"github.com/spf13/cobra"
)

var (
	noHooks    bool
	branchName string
	forceRm    bool
)

var wtCmd = &cobra.Command{
	Use:   "wt",
	Short: "Manage git worktrees",
	Long:  `Create, list, and remove git worktrees with automatic file copying and setup hooks.`,
}

var wtAddCmd = &cobra.Command{
	Use:   "add <name> [branch]",
	Short: "Create a new worktree",
	Long: `Create a new git worktree with automatic file copying and setup hooks.

If no branch is specified, creates a new branch from HEAD with the given name.
If a branch is specified, checks out that existing branch.
Use -b to create a new branch with a custom name.`,
	Example: `  forge wt add my-feature              # New branch from HEAD
  forge wt add my-feature feat/foo     # Track existing branch
  forge wt add my-feature -b feat/foo  # Create new branch with custom name
  forge wt add my-feature --no-hooks   # Skip post-create hooks`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runWtAdd,
}

var wtRmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Remove a worktree",
	Long:  `Remove a git worktree. Use --force to remove even if the worktree has uncommitted changes.`,
	Example: `  forge wt rm my-feature
  forge wt rm my-feature --force`,
	Args: cobra.ExactArgs(1),
	RunE: runWtRm,
}

var wtListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all worktrees",
	Long:  `List all git worktrees with their paths and branches.`,
	Args:  cobra.NoArgs,
	RunE:  runWtList,
}

var wtInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create .forge.yaml config template",
	Long:  `Create a .forge.yaml configuration file in the current git repository root.`,
	Args:  cobra.NoArgs,
	RunE:  runWtInit,
}

func init() {
	rootCmd.AddCommand(wtCmd)
	wtCmd.AddCommand(wtAddCmd)
	wtCmd.AddCommand(wtRmCmd)
	wtCmd.AddCommand(wtListCmd)
	wtCmd.AddCommand(wtInitCmd)

	wtAddCmd.Flags().BoolVar(&noHooks, "no-hooks", false, "Skip post-create hooks")
	wtAddCmd.Flags().StringVarP(&branchName, "branch", "b", "", "Create a new branch with this name")

	wtRmCmd.Flags().BoolVar(&forceRm, "force", false, "Force remove even if dirty")
}

func runWtAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	var branch string
	if len(args) > 1 {
		branch = args[1]
	}

	// Find git root
	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	// Load config
	cfg, err := config.Load(gitRoot)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Determine worktree path
	wtDir := filepath.Join(gitRoot, cfg.Worktree.Dir, name)

	// Create worktree
	if branchName != "" {
		// Create new branch with custom name
		err = git.WorktreeAdd(wtDir, branchName, true)
	} else if branch != "" {
		// Track existing branch
		err = git.WorktreeAdd(wtDir, branch, false)
	} else {
		// New branch from HEAD with name as branch name
		err = git.WorktreeAdd(wtDir, name, true)
	}
	if err != nil {
		return fmt.Errorf("creating worktree: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Created worktree at %s\n", wtDir)

	// Copy files
	for _, file := range cfg.Worktree.Copy {
		src := filepath.Join(gitRoot, file)
		dst := filepath.Join(wtDir, file)

		if err := fileutil.CopyFile(src, dst); err != nil {
			// Don't fail on missing files, just warn
			if os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "Warning: %s not found, skipping\n", file)
				continue
			}
			return fmt.Errorf("copying %s: %w", file, err)
		}
		fmt.Fprintf(os.Stderr, "Copied %s\n", file)
	}

	// Run hooks
	if !noHooks && len(cfg.Worktree.Hooks) > 0 {
		fmt.Fprintf(os.Stderr, "Running setup hooks...\n")
		for _, hook := range cfg.Worktree.Hooks {
			fmt.Fprintf(os.Stderr, "  $ %s\n", hook)
			hookCmd := exec.Command("sh", "-c", hook)
			hookCmd.Dir = wtDir
			hookCmd.Stdout = os.Stderr
			hookCmd.Stderr = os.Stderr
			if err := hookCmd.Run(); err != nil {
				return fmt.Errorf("running hook %q: %w", hook, err)
			}
		}
	}

	fmt.Printf("%s\n", wtDir)
	return nil
}

func runWtRm(cmd *cobra.Command, args []string) error {
	name := args[0]

	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	cfg, err := config.Load(gitRoot)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	wtDir := filepath.Join(gitRoot, cfg.Worktree.Dir, name)

	if err := git.WorktreeRemove(wtDir, forceRm); err != nil {
		return fmt.Errorf("removing worktree: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Removed worktree %s\n", name)
	return nil
}

func runWtList(cmd *cobra.Command, args []string) error {
	worktrees, err := git.WorktreeList()
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	// Find max lengths for alignment
	maxName := 0
	maxPath := 0
	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		if len(name) > maxName {
			maxName = len(name)
		}
		if len(wt.Path) > maxPath {
			maxPath = len(wt.Path)
		}
	}

	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		fmt.Printf("%-*s  %-*s  (%s)\n", maxName, name, maxPath, wt.Path, wt.Branch)
	}

	return nil
}

func runWtInit(cmd *cobra.Command, args []string) error {
	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	configPath := filepath.Join(gitRoot, ".forge.yaml")

	if _, err := os.Stat(configPath); err == nil {
		return fmt.Errorf(".forge.yaml already exists")
	}

	template := strings.TrimPrefix(`
# .forge.yaml - Forge configuration for this repo
worktree:
  # Directory where worktrees are created (relative to git root)
  dir: worktrees

  # Files to copy from main worktree to new worktrees
  copy:
    - .env
    # - .secrets.env

  # Commands to run after creating a worktree
  hooks:
    # - uv venv && uv sync
    # - npm install
`, "\n")

	if err := os.WriteFile(configPath, []byte(template), 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Created %s\n", configPath)
	return nil
}
