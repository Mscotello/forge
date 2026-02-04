package cmd

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

//go:embed claude_instructions.md
var forgeClaudeInstructions string

var claudeCmd = &cobra.Command{
	Use:   "claude",
	Short: "Manage Claude Code integration",
	Long:  `Commands for integrating forge with Claude Code.`,
}

var claudeInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Add forge instructions to CLAUDE.md",
	Long: `Add forge usage instructions to your project's CLAUDE.md file.

Creates or appends to CLAUDE.md in the current directory with
instructions for using forge feature tracking.`,
	Example: `  forge claude init           # Add to ./CLAUDE.md
  forge claude init --global  # Add to ~/.claude/CLAUDE.md`,
	Args: cobra.NoArgs,
	RunE: runClaudeInit,
}

var claudeGlobal bool

func init() {
	rootCmd.AddCommand(claudeCmd)
	claudeCmd.AddCommand(claudeInitCmd)

	claudeInitCmd.Flags().BoolVarP(&claudeGlobal, "global", "g", false, "Add to global ~/.claude/CLAUDE.md")
}

func runClaudeInit(cmd *cobra.Command, args []string) error {
	var targetPath string

	if claudeGlobal {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("getting home directory: %w", err)
		}
		claudeDir := filepath.Join(homeDir, ".claude")
		if err := os.MkdirAll(claudeDir, 0755); err != nil {
			return fmt.Errorf("creating .claude directory: %w", err)
		}
		targetPath = filepath.Join(claudeDir, "CLAUDE.md")
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getting current directory: %w", err)
		}
		targetPath = filepath.Join(cwd, "CLAUDE.md")
	}

	// Check if file exists
	var existingContent []byte
	if data, err := os.ReadFile(targetPath); err == nil {
		existingContent = data
	}

	// Check if forge section already exists
	if len(existingContent) > 0 {
		contentStr := string(existingContent)
		if contains(contentStr, "# Forge Feature Tracking") {
			fmt.Fprintf(os.Stderr, "Forge instructions already present in %s\n", targetPath)
			return nil
		}

		// Append to existing file
		newContent := string(existingContent) + "\n\n" + forgeClaudeInstructions
		if err := os.WriteFile(targetPath, []byte(newContent), 0644); err != nil {
			return fmt.Errorf("writing file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Appended forge instructions to %s\n", targetPath)
	} else {
		// Create new file
		if err := os.WriteFile(targetPath, []byte(forgeClaudeInstructions), 0644); err != nil {
			return fmt.Errorf("writing file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Created %s with forge instructions\n", targetPath)
	}

	return nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
