package ci

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Workflow represents a GitHub Actions workflow file.
type Workflow struct {
	Name string            `yaml:"name"`
	On   interface{}       `yaml:"on"` // Can be string, slice, or map
	Env  map[string]string `yaml:"env"`
	Jobs map[string]*Job   `yaml:"jobs"`
}

// Job represents a job in a GitHub Actions workflow.
type Job struct {
	Name   string            `yaml:"name"`
	RunsOn interface{}       `yaml:"runs-on"` // Can be string or slice
	Needs  Needs             `yaml:"needs"`
	Env    map[string]string `yaml:"env"`
	Steps  []Step            `yaml:"steps"`
	If     string            `yaml:"if"`
}

// Needs handles the "needs" field which can be a string or slice.
type Needs []string

func (n *Needs) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		*n = []string{value.Value}
	case yaml.SequenceNode:
		var needs []string
		if err := value.Decode(&needs); err != nil {
			return err
		}
		*n = needs
	}
	return nil
}

// Step represents a step in a job.
type Step struct {
	Name             string            `yaml:"name"`
	Run              string            `yaml:"run"`
	Uses             string            `yaml:"uses"`
	With             map[string]string `yaml:"with"`
	Env              map[string]string `yaml:"env"`
	WorkingDirectory string            `yaml:"working-directory"`
	If               string            `yaml:"if"`
	Shell            string            `yaml:"shell"`
}

// LoadWorkflow loads a single workflow file.
func LoadWorkflow(path string) (*Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var wf Workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return nil, err
	}

	return &wf, nil
}

// LoadWorkflows loads all workflow files from a directory.
func LoadWorkflows(workflowDir string) (map[string]*Workflow, error) {
	workflows := make(map[string]*Workflow)

	entries, err := os.ReadDir(workflowDir)
	if err != nil {
		if os.IsNotExist(err) {
			return workflows, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml") {
			continue
		}

		path := filepath.Join(workflowDir, name)
		wf, err := LoadWorkflow(path)
		if err != nil {
			return nil, err
		}

		// Use filename without extension as key
		key := strings.TrimSuffix(strings.TrimSuffix(name, ".yml"), ".yaml")
		workflows[key] = wf
	}

	return workflows, nil
}

// FindWorkflowDir finds the .github/workflows directory from the given root.
func FindWorkflowDir(root string) string {
	return filepath.Join(root, ".github", "workflows")
}

// TranslateExpression converts GitHub Actions expressions to shell variables.
// ${{ env.VAR }} -> $VAR
// ${{ secrets.X }} -> (empty or placeholder)
// ${{ github.X }} -> (context-specific handling)
func TranslateExpression(expr string) string {
	// Pattern to match ${{ ... }}
	re := regexp.MustCompile(`\$\{\{\s*([^}]+)\s*\}\}`)

	return re.ReplaceAllStringFunc(expr, func(match string) string {
		// Extract the inner expression
		inner := re.FindStringSubmatch(match)[1]
		inner = strings.TrimSpace(inner)

		// Handle env.VAR
		if strings.HasPrefix(inner, "env.") {
			varName := strings.TrimPrefix(inner, "env.")
			return "$" + varName
		}

		// Handle secrets.X - return empty for local runs
		if strings.HasPrefix(inner, "secrets.") {
			return ""
		}

		// Handle github.workspace
		if inner == "github.workspace" {
			return "."
		}

		// Handle github.event_name, github.ref, etc. - return placeholders
		if strings.HasPrefix(inner, "github.") {
			return ""
		}

		// Handle matrix.X - return empty (matrix not supported locally)
		if strings.HasPrefix(inner, "matrix.") {
			return ""
		}

		// Handle runner.X
		if strings.HasPrefix(inner, "runner.") {
			return ""
		}

		// Handle inputs.X - return empty
		if strings.HasPrefix(inner, "inputs.") {
			return ""
		}

		// Default: return empty for unhandled expressions
		return ""
	})
}

// IsRunnableStep returns true if the step can be run locally.
func IsRunnableStep(step Step) bool {
	// Steps with "uses:" are marketplace actions, not directly runnable
	if step.Uses != "" {
		return false
	}

	// Must have a "run:" command
	return step.Run != ""
}

// GetJobOrder returns jobs in dependency order (topological sort).
func GetJobOrder(jobs map[string]*Job) ([]string, error) {
	// Build dependency graph
	inDegree := make(map[string]int)
	dependents := make(map[string][]string)

	for name := range jobs {
		inDegree[name] = 0
	}

	for name, job := range jobs {
		for _, dep := range job.Needs {
			if _, exists := jobs[dep]; exists {
				inDegree[name]++
				dependents[dep] = append(dependents[dep], name)
			}
		}
	}

	// Kahn's algorithm for topological sort
	var queue []string
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	var order []string
	for len(queue) > 0 {
		// Pop first element
		current := queue[0]
		queue = queue[1:]
		order = append(order, current)

		for _, dep := range dependents[current] {
			inDegree[dep]--
			if inDegree[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}

	return order, nil
}
