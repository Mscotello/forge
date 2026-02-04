package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Mscotello/forge/internal/ci"
	"github.com/Mscotello/forge/internal/config"
	"github.com/Mscotello/forge/internal/git"
	"github.com/spf13/cobra"
)

var (
	ciIntegration bool
	ciAll         bool
	ciDryRun      bool
	ciWorkflow    string
)

var ciCmd = &cobra.Command{
	Use:   "ci",
	Short: "Run CI checks locally",
	Long: `Run GitHub Actions workflow jobs locally before pushing.

By default, runs quick checks (lint) and unit tests.
Use --integration to include integration tests.
Use --all to run everything including builds.`,
	Example: `  forge ci                      # Run default checks (lint + tests)
  forge ci --integration        # Include integration tests
  forge ci --all                # Run everything
  forge ci --dry-run            # Show what would run
  forge ci -w pr                # Run jobs from pr.yml workflow`,
	RunE: runCi,
}

var ciListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available CI jobs",
	Long:  `List all jobs from GitHub Actions workflows with their categories.`,
	Example: `  forge ci list
  forge ci list --all           # Include build jobs`,
	RunE: runCiList,
}

var ciRunCmd = &cobra.Command{
	Use:   "run <job>",
	Short: "Run a specific CI job",
	Long: `Run a specific job by name.

Use "forge ci list" to see available job names.
For jobs in multiple workflows, use "workflow:job" format.`,
	Example: `  forge ci run lint
  forge ci run test
  forge ci run pr:test          # Job from specific workflow`,
	Args: cobra.ExactArgs(1),
	RunE: runCiRun,
}

var ciInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create .forge-ci.yaml config",
	Long:  `Create a .forge-ci.yaml configuration file for customizing local CI behavior.`,
	RunE:  runCiInit,
}

func init() {
	rootCmd.AddCommand(ciCmd)
	ciCmd.AddCommand(ciListCmd)
	ciCmd.AddCommand(ciRunCmd)
	ciCmd.AddCommand(ciInitCmd)

	// Flags for main ci command
	ciCmd.Flags().BoolVar(&ciIntegration, "integration", false, "Include integration tests")
	ciCmd.Flags().BoolVar(&ciAll, "all", false, "Run all jobs including builds")
	ciCmd.Flags().BoolVar(&ciDryRun, "dry-run", false, "Show what would run without executing")
	ciCmd.Flags().StringVarP(&ciWorkflow, "workflow", "w", "", "Run jobs from specific workflow (e.g., 'pr')")

	// Flags for list command
	ciListCmd.Flags().BoolVar(&ciAll, "all", false, "Show all jobs including builds")

	// Flags for run command
	ciRunCmd.Flags().BoolVar(&ciDryRun, "dry-run", false, "Show what would run without executing")
}

func runCi(cmd *cobra.Command, args []string) error {
	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	// Load CI config
	ciCfg, err := config.LoadCIConfig(gitRoot)
	if err != nil {
		return fmt.Errorf("loading CI config: %w", err)
	}

	workflows, err := loadWorkflows(gitRoot)
	if err != nil {
		return err
	}

	if len(workflows) == 0 {
		return fmt.Errorf("no workflow files found in .github/workflows/")
	}

	// Filter to specific workflow if requested (flag takes precedence over config)
	workflowFilter := ciWorkflow
	if workflowFilter == "" && ciCfg.CI.Workflow != "" {
		workflowFilter = ciCfg.CI.Workflow
	}
	if workflowFilter != "" {
		if wf, ok := workflows[workflowFilter]; ok {
			workflows = map[string]*ci.Workflow{workflowFilter: wf}
		} else {
			return fmt.Errorf("workflow %q not found", workflowFilter)
		}
	}

	runner := ci.NewRunner(gitRoot)
	runner.DryRun = ciDryRun

	// Add env from config
	for k, v := range ciCfg.CI.Env {
		runner.Env[k] = v
	}

	// Build skip set
	skipSet := make(map[string]bool)
	for _, job := range ciCfg.CI.SkipJobs {
		skipSet[job] = true
	}

	var results []*ci.JobResult

	for wfName, wf := range workflows {
		// Filter jobs based on flags
		filteredJobs := ci.FilterJobs(wf.Jobs, ciIntegration, ciAll)

		if len(filteredJobs) == 0 {
			continue
		}

		// Get jobs in dependency order
		order, err := ci.GetJobOrder(filteredJobs)
		if err != nil {
			return fmt.Errorf("ordering jobs: %w", err)
		}

		for _, jobName := range order {
			// Check if job should be skipped
			displayName := jobName
			if len(workflows) > 1 {
				displayName = wfName + ":" + jobName
			}

			if skipSet[jobName] || skipSet[displayName] {
				fmt.Fprintf(os.Stderr, "\033[2mSkipping %s (in skip_jobs)\033[0m\n", displayName)
				continue
			}

			job := filteredJobs[jobName]

			result := runner.RunJob(displayName, job, wf.Env)
			results = append(results, result)

			if !result.Success {
				runner.PrintSummary(results)
				return fmt.Errorf("job %s failed", displayName)
			}
		}
	}

	runner.PrintSummary(results)

	return nil
}

func runCiList(cmd *cobra.Command, args []string) error {
	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	workflows, err := loadWorkflows(gitRoot)
	if err != nil {
		return err
	}

	if len(workflows) == 0 {
		fmt.Fprintf(os.Stderr, "No workflow files found in .github/workflows/\n")
		return nil
	}

	// Find max lengths for alignment
	maxName := 0
	maxCategory := 0

	type jobDisplay struct {
		name     string
		category string
		workflow string
		excluded bool
	}

	var jobs []jobDisplay

	for wfName, wf := range workflows {
		for jobName, job := range wf.Jobs {
			category := ci.CategorizeJob(jobName, job)

			displayName := jobName
			if len(workflows) > 1 {
				displayName = wfName + ":" + jobName
			}

			excluded := false
			if category == ci.CategoryIntegration && !ciAll {
				excluded = true
			}
			if category == ci.CategoryBuild && !ciAll {
				excluded = true
			}

			catStr := ci.CategoryString(category)

			jobs = append(jobs, jobDisplay{
				name:     displayName,
				category: catStr,
				workflow: wfName,
				excluded: excluded,
			})

			if len(displayName) > maxName {
				maxName = len(displayName)
			}
			if len(catStr) > maxCategory {
				maxCategory = len(catStr)
			}
		}
	}

	// Print jobs
	for _, j := range jobs {
		flags := ""
		if j.excluded {
			if j.category == "integration" {
				flags = " (--integration)"
			} else if j.category == "build" {
				flags = " (--all)"
			}
		}
		fmt.Printf("%-*s  %-*s%s\n", maxName, j.name, maxCategory, j.category, flags)
	}

	return nil
}

func runCiRun(cmd *cobra.Command, args []string) error {
	jobName := args[0]

	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	workflows, err := loadWorkflows(gitRoot)
	if err != nil {
		return err
	}

	wf, actualJobName, job := ci.FindJob(workflows, jobName)
	if job == nil {
		return fmt.Errorf("job %q not found", jobName)
	}

	runner := ci.NewRunner(gitRoot)
	runner.DryRun = ciDryRun

	result := runner.RunJob(actualJobName, job, wf.Env)
	runner.PrintSummary([]*ci.JobResult{result})

	if !result.Success {
		return fmt.Errorf("job %s failed", jobName)
	}

	return nil
}

func runCiInit(cmd *cobra.Command, args []string) error {
	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	configPath := filepath.Join(gitRoot, ".forge-ci.yaml")

	if _, err := os.Stat(configPath); err == nil {
		return fmt.Errorf(".forge-ci.yaml already exists")
	}

	template := strings.TrimPrefix(`
# .forge-ci.yaml - Local CI configuration
ci:
  # Default workflow to run (filename without .yml)
  workflow: ""

  # Jobs to run by default (empty = all quick + test jobs)
  default_jobs: []

  # Jobs to always skip locally
  skip_jobs: []
    # - build-docker
    # - deploy

  # Environment variables for local runs
  env: {}
    # PYTHON_VERSION: "3.12"
    # NODE_VERSION: "20"
`, "\n")

	if err := os.WriteFile(configPath, []byte(template), 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Created %s\n", configPath)
	return nil
}

func loadWorkflows(gitRoot string) (map[string]*ci.Workflow, error) {
	workflowDir := ci.FindWorkflowDir(gitRoot)
	return ci.LoadWorkflows(workflowDir)
}
