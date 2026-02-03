package ci

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner executes CI jobs locally.
type Runner struct {
	RootDir    string
	Env        map[string]string
	DryRun     bool
	Verbose    bool
	Stdout     io.Writer
	Stderr     io.Writer
}

// NewRunner creates a new runner with default settings.
func NewRunner(rootDir string) *Runner {
	return &Runner{
		RootDir: rootDir,
		Env:     make(map[string]string),
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	}
}

// JobResult contains the result of running a job.
type JobResult struct {
	JobName     string
	Success     bool
	StepResults []StepResult
	Error       error
}

// StepResult contains the result of running a step.
type StepResult struct {
	StepName string
	Success  bool
	Skipped  bool
	Output   string
	Error    error
}

// RunJob executes a single job.
func (r *Runner) RunJob(jobName string, job *Job, workflowEnv map[string]string) *JobResult {
	result := &JobResult{
		JobName: jobName,
		Success: true,
	}

	// Merge environment variables: workflow -> job -> runner
	env := make(map[string]string)
	for k, v := range workflowEnv {
		env[k] = v
	}
	for k, v := range job.Env {
		env[k] = v
	}
	for k, v := range r.Env {
		env[k] = v
	}

	displayName := jobName
	if job.Name != "" {
		displayName = job.Name
	}

	r.printHeader(fmt.Sprintf("Job: %s", displayName))

	for i, step := range job.Steps {
		stepResult := r.runStep(i+1, step, env)
		result.StepResults = append(result.StepResults, stepResult)

		if !stepResult.Success && !stepResult.Skipped {
			result.Success = false
			result.Error = stepResult.Error
			break
		}
	}

	return result
}

func (r *Runner) runStep(stepNum int, step Step, jobEnv map[string]string) StepResult {
	result := StepResult{
		StepName: step.Name,
		Success:  true,
	}

	// Skip non-runnable steps (uses: actions)
	if !IsRunnableStep(step) {
		if step.Uses != "" {
			r.printSkipped(stepNum, step.Name, fmt.Sprintf("uses: %s", step.Uses))
		}
		result.Skipped = true
		return result
	}

	// Determine step name for display
	stepName := step.Name
	if stepName == "" {
		// Truncate command for display
		cmd := strings.TrimSpace(step.Run)
		if idx := strings.Index(cmd, "\n"); idx > 0 {
			cmd = cmd[:idx] + "..."
		}
		if len(cmd) > 50 {
			cmd = cmd[:47] + "..."
		}
		stepName = cmd
	}

	r.printStep(stepNum, stepName)

	// Merge step environment
	env := make(map[string]string)
	for k, v := range jobEnv {
		env[k] = v
	}
	for k, v := range step.Env {
		env[k] = v
	}

	// Translate the command
	cmd := TranslateExpression(step.Run)

	// Determine working directory
	workDir := r.RootDir
	if step.WorkingDirectory != "" {
		wd := TranslateExpression(step.WorkingDirectory)
		if strings.HasPrefix(wd, "/") {
			workDir = wd
		} else {
			workDir = fmt.Sprintf("%s/%s", r.RootDir, wd)
		}
	}

	if r.DryRun {
		r.printDryRun(cmd, workDir)
		return result
	}

	// Execute the command
	shell := step.Shell
	if shell == "" {
		shell = "bash"
	}

	var shellCmd *exec.Cmd
	switch shell {
	case "bash":
		shellCmd = exec.Command("bash", "-e", "-c", cmd)
	case "sh":
		shellCmd = exec.Command("sh", "-e", "-c", cmd)
	default:
		shellCmd = exec.Command("bash", "-e", "-c", cmd)
	}

	shellCmd.Dir = workDir
	shellCmd.Stdout = r.Stdout
	shellCmd.Stderr = r.Stderr

	// Set environment
	shellCmd.Env = os.Environ()
	for k, v := range env {
		shellCmd.Env = append(shellCmd.Env, fmt.Sprintf("%s=%s", k, TranslateExpression(v)))
	}

	if err := shellCmd.Run(); err != nil {
		result.Success = false
		result.Error = err
		r.printError(err)
	}

	return result
}

func (r *Runner) printHeader(text string) {
	fmt.Fprintf(r.Stderr, "\n\033[1;36m=== %s ===\033[0m\n", text)
}

func (r *Runner) printStep(num int, name string) {
	fmt.Fprintf(r.Stderr, "\033[1;33m[%d]\033[0m %s\n", num, name)
}

func (r *Runner) printSkipped(num int, name string, reason string) {
	displayName := name
	if displayName == "" {
		displayName = reason
	}
	fmt.Fprintf(r.Stderr, "\033[1;33m[%d]\033[0m \033[2m%s (skipped: %s)\033[0m\n", num, displayName, reason)
}

func (r *Runner) printDryRun(cmd string, workDir string) {
	fmt.Fprintf(r.Stderr, "\033[2m    [dry-run] would execute in %s:\033[0m\n", workDir)
	lines := strings.Split(cmd, "\n")
	for _, line := range lines {
		fmt.Fprintf(r.Stderr, "\033[2m      %s\033[0m\n", line)
	}
}

func (r *Runner) printError(err error) {
	fmt.Fprintf(r.Stderr, "\033[1;31m    Error: %v\033[0m\n", err)
}

// PrintSummary prints a summary of job results.
func (r *Runner) PrintSummary(results []*JobResult) {
	fmt.Fprintf(r.Stderr, "\n\033[1;36m=== Summary ===\033[0m\n")

	passed := 0
	failed := 0

	for _, result := range results {
		status := "\033[1;32m\u2713\033[0m"
		if !result.Success {
			status = "\033[1;31m\u2717\033[0m"
			failed++
		} else {
			passed++
		}
		fmt.Fprintf(r.Stderr, "  %s %s\n", status, result.JobName)
	}

	fmt.Fprintf(r.Stderr, "\n")
	if failed > 0 {
		fmt.Fprintf(r.Stderr, "\033[1;31m%d failed\033[0m, %d passed\n", failed, passed)
	} else {
		fmt.Fprintf(r.Stderr, "\033[1;32m%d passed\033[0m\n", passed)
	}
}
