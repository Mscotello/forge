package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "Personal CLI toolkit for automating development tasks",
	Long: `forge is a CLI toolkit for automating common development tasks.

Built for personal productivity with extensibility in mind.`,
	Version: version,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetVersionTemplate(fmt.Sprintf("forge version %s\n", version))
}
