package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Mscotello/forge/internal/feature"
	"github.com/Mscotello/forge/internal/mcp"
	"github.com/spf13/cobra"
)

const dockerImageName = "forge-mcp"
const dockerContainerName = "forge-mcp-server"

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP server for feature tracking",
	Long:  `Model Context Protocol server for agent integration.`,
}

var mcpServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server",
	Long: `Start the MCP server on stdin/stdout.

The server implements the Model Context Protocol (MCP) and provides
tools for feature tracking that can be used by AI agents.

Run 'forge mcp usage' for detailed documentation on all available tools.`,
	Args: cobra.NoArgs,
	RunE: runMCPServe,
}

var mcpUsageCmd = &cobra.Command{
	Use:   "usage",
	Short: "Show detailed MCP tool documentation",
	Long:  `Display comprehensive documentation for all MCP tools and how to use them.`,
	Args:  cobra.NoArgs,
	Run:   runMCPUsage,
}

var mcpBuildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the Docker image",
	Long:  `Build the forge-mcp Docker image from the Dockerfile.`,
	Args:  cobra.NoArgs,
	RunE:  runMCPBuild,
}

var mcpStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the MCP server in Docker",
	Long: `Start the MCP server in a Docker container.

The container runs in interactive mode so it can communicate via stdin/stdout.
The database directory (~/.config/forge) is mounted for persistence.`,
	Args: cobra.NoArgs,
	RunE: runMCPStart,
}

var mcpStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the MCP server container",
	Long:  `Stop and remove the running MCP server container.`,
	Args:  cobra.NoArgs,
	RunE:  runMCPStop,
}

var mcpRestartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the MCP server container",
	Long:  `Rebuild the Docker image and restart the container.`,
	Args:  cobra.NoArgs,
	RunE:  runMCPRestart,
}

var mcpLogsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Show MCP server container logs",
	Long:  `Display logs from the MCP server container.`,
	Args:  cobra.NoArgs,
	RunE:  runMCPLogs,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
	mcpCmd.AddCommand(mcpServeCmd)
	mcpCmd.AddCommand(mcpUsageCmd)
	mcpCmd.AddCommand(mcpBuildCmd)
	mcpCmd.AddCommand(mcpStartCmd)
	mcpCmd.AddCommand(mcpStopCmd)
	mcpCmd.AddCommand(mcpRestartCmd)
	mcpCmd.AddCommand(mcpLogsCmd)
}

func runMCPServe(cmd *cobra.Command, args []string) error {
	db, err := feature.OpenDefault()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	server := mcp.NewServer(db, version)
	return server.Run()
}

func runMCPUsage(cmd *cobra.Command, args []string) {
	fmt.Print(mcpUsageDoc)
}

func getDockerContext() (string, error) {
	// Find the directory containing the Dockerfile (git root or current dir)
	gitRoot, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err == nil {
		return filepath.Clean(string(gitRoot[:len(gitRoot)-1])), nil
	}
	return os.Getwd()
}

func runMCPBuild(cmd *cobra.Command, args []string) error {
	ctx, err := getDockerContext()
	if err != nil {
		return fmt.Errorf("getting docker context: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Building Docker image %s...\n", dockerImageName)
	dockerCmd := exec.Command("docker", "build", "-t", dockerImageName, ctx)
	dockerCmd.Stdout = os.Stderr
	dockerCmd.Stderr = os.Stderr
	if err := dockerCmd.Run(); err != nil {
		return fmt.Errorf("building docker image: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Built image %s\n", dockerImageName)
	return nil
}

func runMCPStart(cmd *cobra.Command, args []string) error {
	// Get config directory for volume mount
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("getting config dir: %w", err)
	}
	forgeConfigDir := filepath.Join(configDir, "forge")

	// Ensure config directory exists
	if err := os.MkdirAll(forgeConfigDir, 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	// Check if container already exists
	checkCmd := exec.Command("docker", "ps", "-a", "-q", "-f", "name="+dockerContainerName)
	if out, _ := checkCmd.Output(); len(out) > 0 {
		return fmt.Errorf("container %s already exists (use 'forge mcp stop' first or 'forge mcp restart')", dockerContainerName)
	}

	fmt.Fprintf(os.Stderr, "Starting MCP server container...\n")
	dockerCmd := exec.Command("docker", "run",
		"-d",
		"--name", dockerContainerName,
		"-v", forgeConfigDir+":/root/.config/forge",
		"-i",
		dockerImageName,
	)
	dockerCmd.Stderr = os.Stderr
	if err := dockerCmd.Run(); err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Started container %s\n", dockerContainerName)
	fmt.Fprintf(os.Stderr, "Connect with: docker attach %s\n", dockerContainerName)
	return nil
}

func runMCPStop(cmd *cobra.Command, args []string) error {
	fmt.Fprintf(os.Stderr, "Stopping MCP server container...\n")

	// Stop if running
	stopCmd := exec.Command("docker", "stop", dockerContainerName)
	stopCmd.Run() // Ignore error if not running

	// Remove container
	rmCmd := exec.Command("docker", "rm", dockerContainerName)
	rmCmd.Run() // Ignore error if doesn't exist

	fmt.Fprintf(os.Stderr, "Stopped container %s\n", dockerContainerName)
	return nil
}

func runMCPRestart(cmd *cobra.Command, args []string) error {
	// Stop existing container
	if err := runMCPStop(cmd, args); err != nil {
		// Ignore stop errors
	}

	// Rebuild image
	if err := runMCPBuild(cmd, args); err != nil {
		return err
	}

	// Start new container
	return runMCPStart(cmd, args)
}

func runMCPLogs(cmd *cobra.Command, args []string) error {
	dockerCmd := exec.Command("docker", "logs", "-f", dockerContainerName)
	dockerCmd.Stdout = os.Stdout
	dockerCmd.Stderr = os.Stderr
	return dockerCmd.Run()
}

const mcpUsageDoc = `# Forge MCP Server Usage

The forge MCP server provides tools for tracking multi-phase feature development.
It implements the Model Context Protocol (MCP) over JSON-RPC 2.0 on stdin/stdout.

## Configuration

### Claude Code

Add to ~/.claude/settings.json:

` + "```json" + `
{
  "mcpServers": {
    "forge-feature": {
      "command": "forge",
      "args": ["mcp", "serve"]
    }
  }
}
` + "```" + `

### Manual Testing

` + "```bash" + `
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' | forge mcp serve
` + "```" + `

## Available Tools

### feature_list
List all tracked features across worktrees.

**Input:**
` + "```json" + `
{
  "status": "active"  // optional: "active", "completed", "archived", or "" for all
}
` + "```" + `

**Example:**
` + "```json" + `
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"feature_list","arguments":{}}}
` + "```" + `

### feature_status
Get detailed status of a feature including all phases and PRs as JSON.

**Input:**
` + "```json" + `
{
  "name": "feature-name"  // required
}
` + "```" + `

### feature_doc
Get feature overview as formatted markdown documentation.

**Input:**
` + "```json" + `
{
  "name": "feature-name"  // required
}
` + "```" + `

### feature_init
Initialize a new feature for tracking.

**Input:**
` + "```json" + `
{
  "name": "feature-name",           // required
  "worktree_path": "/path/to/wt",   // required - current working directory
  "git_root": "/path/to/repo",      // required - git repository root
  "branch": "feature-branch",       // optional - git branch name
  "description": "optional desc"
}
` + "```" + `

### phase_list
List all phases for a feature as JSON.

**Input:**
` + "```json" + `
{
  "feature_name": "feature-name"  // required
}
` + "```" + `

### phase_add
Add a new phase to a feature.

**Input:**
` + "```json" + `
{
  "feature_name": "feature-name",   // required
  "name": "Phase Name",             // required
  "description": "optional desc"
}
` + "```" + `

### phase_update
Update a phase status.

**Input:**
` + "```json" + `
{
  "feature_name": "feature-name",   // required
  "phase_number": "1",              // required (as string)
  "status": "in_progress"           // required: "pending", "in_progress", "review", "merged"
}
` + "```" + `

### phase_doc
Get phase documentation as formatted markdown.

**Input:**
` + "```json" + `
{
  "feature_name": "feature-name",   // required
  "phase_number": "1"               // required (as string)
}
` + "```" + `

### pr_link
Link a pull request to a phase.

**Input:**
` + "```json" + `
{
  "feature_name": "feature-name",   // required
  "phase_number": "1",              // required (as string)
  "url": "https://github.com/...",  // required
  "title": "optional PR title"
}
` + "```" + `

### feature_close
Mark a feature as completed.

**Input:**
` + "```json" + `
{
  "name": "feature-name"  // required
}
` + "```" + `

### feature_archive
Archive a completed feature to hide it from default listings.

**Input:**
` + "```json" + `
{
  "name": "feature-name"  // required
}
` + "```" + `

## Common Workflows

### Starting a New Feature

1. Initialize: feature_init with name, worktree_path, git_root
2. Check status: feature_status or feature_doc

### Tracking Progress

1. Update phase: phase_update with status "in_progress"
2. Link PR: pr_link when PR is created
3. Update phase: phase_update with status "review"
4. After merge: phase_update with status "merged"

### Adding Phases

1. Add phase: phase_add with name and description
2. Set current: Use CLI ` + "`forge feature phase set <n>`" + `

### Completing a Feature

1. Ensure all phases are "merged"
2. Close: feature_close
3. Archive (optional): feature_archive to hide from default list

## Database Location

Features are stored in ~/.config/forge/features.db (SQLite).
This database is shared across all worktrees and repositories.
`
