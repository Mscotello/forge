package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Mscotello/forge/internal/config"
	"github.com/Mscotello/forge/internal/feature"
	"github.com/Mscotello/forge/internal/linear"
	"github.com/spf13/cobra"
)

var linearCmd = &cobra.Command{
	Use:   "linear",
	Short: "Linear integration commands",
	Long:  `Commands for integrating forge with Linear for team collaboration.`,
}

var linearAuthCmd = &cobra.Command{
	Use:   "auth",
	Short: "Set up Linear authentication",
	Long: `Configure Linear API key and default team.

You can get an API key from Linear Settings > API > Personal API keys.
The key should start with 'lin_api_'.`,
	Example: `  forge linear auth                    # Interactive setup
  forge linear auth --key lin_api_xxx  # Set key directly`,
	Args: cobra.NoArgs,
	RunE: runLinearAuth,
}

var linearStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show Linear connection status",
	Long:  `Display the current Linear API connection status and configuration.`,
	Args:  cobra.NoArgs,
	RunE:  runLinearStatus,
}

var linearTeamsCmd = &cobra.Command{
	Use:   "teams",
	Short: "List available Linear teams",
	Long:  `List all Linear teams accessible with the configured API key.`,
	Args:  cobra.NoArgs,
	RunE:  runLinearTeams,
}

var linearDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable Linear integration",
	Long:  `Disable Linear integration without removing credentials.`,
	Args:  cobra.NoArgs,
	RunE:  runLinearDisable,
}

var linearEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable Linear integration",
	Long:  `Enable Linear integration (credentials must already be configured).`,
	Args:  cobra.NoArgs,
	RunE:  runLinearEnable,
}

var linearSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync feature to Linear",
	Long: `Sync a feature to Linear.

Creates a Linear project if not linked, and syncs all phases as issues.
Use --name to sync a specific feature, or --all for all active features.`,
	Example: `  forge linear sync                          # Sync current feature
  forge linear sync --name my-feature        # Sync by name
  forge linear sync --all                    # Sync all active features`,
	Args: cobra.NoArgs,
	RunE: runLinearSync,
}

var linearLinkCmd = &cobra.Command{
	Use:   "link <project-id>",
	Short: "Link Linear project to feature",
	Long: `Link an existing Linear project to the current feature.

The project ID can be found in the Linear project URL or settings.`,
	Example: `  forge linear link abc123def456`,
	Args:    cobra.ExactArgs(1),
	RunE:    runLinearLink,
}

var linearUnlinkCmd = &cobra.Command{
	Use:   "unlink",
	Short: "Remove Linear association",
	Long:  `Remove the Linear project association from the current feature.`,
	Args:  cobra.NoArgs,
	RunE:  runLinearUnlink,
}

var linearOpenCmd = &cobra.Command{
	Use:   "open",
	Short: "Open Linear project in browser",
	Long:  `Open the current feature's Linear project in your default browser.`,
	Args:  cobra.NoArgs,
	RunE:  runLinearOpen,
}

var linearAPIKey string
var linearSyncAll bool
var linearSyncName string

func init() {
	rootCmd.AddCommand(linearCmd)

	linearCmd.AddCommand(linearAuthCmd)
	linearCmd.AddCommand(linearStatusCmd)
	linearCmd.AddCommand(linearTeamsCmd)
	linearCmd.AddCommand(linearDisableCmd)
	linearCmd.AddCommand(linearEnableCmd)
	linearCmd.AddCommand(linearSyncCmd)
	linearCmd.AddCommand(linearLinkCmd)
	linearCmd.AddCommand(linearUnlinkCmd)
	linearCmd.AddCommand(linearOpenCmd)

	linearAuthCmd.Flags().StringVar(&linearAPIKey, "key", "", "Linear API key")
	linearSyncCmd.Flags().BoolVar(&linearSyncAll, "all", false, "Sync all active features")
	linearSyncCmd.Flags().StringVarP(&linearSyncName, "name", "n", "", "Feature name to sync")
}

func runLinearAuth(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiKey := linearAPIKey

	// If no key provided, prompt for it
	if apiKey == "" {
		fmt.Fprint(os.Stderr, "Enter your Linear API key: ")
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading input: %w", err)
		}
		apiKey = strings.TrimSpace(input)
	}

	if apiKey == "" {
		return fmt.Errorf("API key is required")
	}

	// Validate the API key
	fmt.Fprintln(os.Stderr, "Validating API key...")
	user, err := linear.ValidateAPIKey(ctx, apiKey)
	if err != nil {
		return fmt.Errorf("invalid API key: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Authenticated as: %s (%s)\n\n", user.Name, user.Email)

	// Get available teams
	client := linear.NewClient(apiKey)
	teams, err := client.GetTeams(ctx)
	if err != nil {
		return fmt.Errorf("fetching teams: %w", err)
	}

	if len(teams) == 0 {
		return fmt.Errorf("no teams found for this account")
	}

	// Let user select a team
	fmt.Fprintln(os.Stderr, "Available teams:")
	for i, team := range teams {
		fmt.Fprintf(os.Stderr, "  %d. %s (%s)\n", i+1, team.Name, team.Key)
	}
	fmt.Fprintln(os.Stderr)

	var selectedTeam linear.Team
	if len(teams) == 1 {
		selectedTeam = teams[0]
		fmt.Fprintf(os.Stderr, "Using team: %s\n", selectedTeam.Name)
	} else {
		fmt.Fprint(os.Stderr, "Select team number: ")
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading input: %w", err)
		}
		input = strings.TrimSpace(input)

		var teamNum int
		if _, err := fmt.Sscanf(input, "%d", &teamNum); err != nil || teamNum < 1 || teamNum > len(teams) {
			return fmt.Errorf("invalid team selection")
		}
		selectedTeam = teams[teamNum-1]
	}

	// Save credentials
	if err := linear.SaveCredentials(apiKey, selectedTeam.ID, true); err != nil {
		return fmt.Errorf("saving credentials: %w", err)
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintf(os.Stderr, "Linear integration configured successfully!\n")
	fmt.Fprintf(os.Stderr, "  User: %s\n", user.Name)
	fmt.Fprintf(os.Stderr, "  Team: %s (%s)\n", selectedTeam.Name, selectedTeam.Key)

	configPath, _ := config.GlobalConfigPath()
	fmt.Fprintf(os.Stderr, "  Config: %s\n", configPath)

	return nil
}

func runLinearStatus(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	status, err := linear.GetAuthStatus(ctx)
	if err != nil {
		return fmt.Errorf("getting status: %w", err)
	}

	if !status.HasAPIKey {
		fmt.Println("Linear: not configured")
		fmt.Println()
		fmt.Println("Run 'forge linear auth' to set up Linear integration.")
		return nil
	}

	if !status.Connected {
		fmt.Println("Linear: authentication failed")
		fmt.Println()
		fmt.Println("Your API key may be invalid or expired.")
		fmt.Println("Run 'forge linear auth' to reconfigure.")
		return nil
	}

	enabledStr := "disabled"
	if status.Enabled {
		enabledStr = "enabled"
	}

	fmt.Printf("Linear: connected (%s)\n", enabledStr)
	if status.User != nil {
		fmt.Printf("  User: %s (%s)\n", status.User.Name, status.User.Email)
	}
	if status.Team != nil {
		fmt.Printf("  Team: %s (%s)\n", status.Team.Name, status.Team.Key)
	} else if status.HasTeamID {
		fmt.Printf("  Team: <not found>\n")
	} else {
		fmt.Printf("  Team: <not configured>\n")
	}

	return nil
}

func runLinearTeams(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := linear.ClientFromConfig()
	if err != nil {
		return err
	}

	teams, err := client.GetTeams(ctx)
	if err != nil {
		return fmt.Errorf("fetching teams: %w", err)
	}

	if len(teams) == 0 {
		fmt.Println("No teams found.")
		return nil
	}

	cfg, _ := config.LoadGlobalConfig()
	currentTeamID := ""
	if cfg != nil {
		currentTeamID = cfg.Linear.TeamID
	}

	for _, team := range teams {
		marker := " "
		if team.ID == currentTeamID {
			marker = "*"
		}
		fmt.Printf("%s %s (%s)\n", marker, team.Name, team.Key)
		if team.Description != "" {
			fmt.Printf("    %s\n", team.Description)
		}
	}

	return nil
}

func runLinearDisable(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	cfg.Linear.Enabled = false
	if err := config.SaveGlobalConfig(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Fprintln(os.Stderr, "Linear integration disabled.")
	return nil
}

func runLinearEnable(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	if cfg.Linear.APIKey == "" {
		return fmt.Errorf("Linear not configured. Run 'forge linear auth' first.")
	}

	cfg.Linear.Enabled = true
	if err := config.SaveGlobalConfig(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Fprintln(os.Stderr, "Linear integration enabled.")
	return nil
}

func runLinearSync(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := feature.OpenDefault()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	syncer, err := linear.NewSyncerFromConfig(db)
	if err != nil {
		return err
	}

	var features []*feature.Feature

	if linearSyncAll {
		// Sync all active features
		list, err := db.List(feature.FeatureStatusActive)
		if err != nil {
			return fmt.Errorf("listing features: %w", err)
		}
		for i := range list {
			features = append(features, &list[i])
		}
	} else if linearSyncName != "" {
		// Sync feature by name
		f, err := db.GetByName(linearSyncName)
		if err != nil {
			return fmt.Errorf("getting feature: %w", err)
		}
		if f == nil {
			return fmt.Errorf("feature not found: %s", linearSyncName)
		}
		features = append(features, f)
	} else {
		// Sync current feature only
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getting cwd: %w", err)
		}

		f, err := db.GetByWorktree(cwd)
		if err != nil {
			return fmt.Errorf("getting feature: %w", err)
		}
		if f == nil {
			return fmt.Errorf("no active feature in current directory")
		}
		features = append(features, f)
	}

	if len(features) == 0 {
		fmt.Println("No features to sync.")
		return nil
	}

	for _, f := range features {
		fmt.Fprintf(os.Stderr, "Syncing %s...\n", f.Name)

		result, err := syncer.SyncFeature(ctx, f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error: %v\n", err)
			continue
		}

		if result.ProjectCreated {
			fmt.Fprintf(os.Stderr, "  Created project: %s\n", result.ProjectURL)
		} else if result.ProjectUpdated {
			fmt.Fprintf(os.Stderr, "  Updated project: %s\n", result.ProjectURL)
		}

		fmt.Fprintf(os.Stderr, "  Issues: %d created, %d updated\n", result.IssuesCreated, result.IssuesUpdated)

		if result.PRsLinked > 0 {
			fmt.Fprintf(os.Stderr, "  PRs linked: %d\n", result.PRsLinked)
		}

		if result.NotesSynced > 0 {
			fmt.Fprintf(os.Stderr, "  Notes synced: %d\n", result.NotesSynced)
		}

		for _, errMsg := range result.Errors {
			fmt.Fprintf(os.Stderr, "  Warning: %s\n", errMsg)
		}
	}

	return nil
}

func runLinearLink(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	projectID := args[0]

	db, err := feature.OpenDefault()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting cwd: %w", err)
	}

	f, err := db.GetByWorktree(cwd)
	if err != nil {
		return fmt.Errorf("getting feature: %w", err)
	}
	if f == nil {
		return fmt.Errorf("no active feature in current directory")
	}

	syncer, err := linear.NewSyncerFromConfig(db)
	if err != nil {
		return err
	}

	if err := syncer.LinkFeature(ctx, f, projectID); err != nil {
		return fmt.Errorf("linking feature: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Linked feature %q to Linear project %s\n", f.Name, projectID)
	return nil
}

func runLinearUnlink(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := feature.OpenDefault()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting cwd: %w", err)
	}

	f, err := db.GetByWorktree(cwd)
	if err != nil {
		return fmt.Errorf("getting feature: %w", err)
	}
	if f == nil {
		return fmt.Errorf("no active feature in current directory")
	}

	if f.LinearProjectID == "" {
		fmt.Println("Feature is not linked to Linear.")
		return nil
	}

	syncer, err := linear.NewSyncerFromConfig(db)
	if err != nil {
		return err
	}

	if err := syncer.UnlinkFeature(ctx, f); err != nil {
		return fmt.Errorf("unlinking feature: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Unlinked feature %q from Linear\n", f.Name)
	return nil
}

func runLinearOpen(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := feature.OpenDefault()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting cwd: %w", err)
	}

	f, err := db.GetByWorktree(cwd)
	if err != nil {
		return fmt.Errorf("getting feature: %w", err)
	}
	if f == nil {
		return fmt.Errorf("no active feature in current directory")
	}

	if f.LinearProjectID == "" {
		return fmt.Errorf("feature not linked to Linear (run 'forge linear sync' first)")
	}

	client, err := linear.ClientFromConfig()
	if err != nil {
		return err
	}

	project, err := client.GetProject(ctx, f.LinearProjectID)
	if err != nil {
		return fmt.Errorf("getting project: %w", err)
	}

	url := project.URL
	if url == "" {
		return fmt.Errorf("project URL not available")
	}

	fmt.Fprintf(os.Stderr, "Opening %s\n", url)
	return openBrowser(url)
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform")
	}
	return cmd.Start()
}
