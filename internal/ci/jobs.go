package ci

import (
	"strings"
)

// JobCategory represents the type of CI job.
type JobCategory int

const (
	CategoryQuick       JobCategory = iota // Lint, format, typecheck
	CategoryTest                           // Unit tests
	CategoryIntegration                    // Integration tests
	CategoryBuild                          // Build, docker
)

// JobInfo contains metadata about a job for filtering.
type JobInfo struct {
	Name     string
	Category JobCategory
	Workflow string
}

// CategorizeJob determines the category of a job based on its name and steps.
func CategorizeJob(name string, job *Job) JobCategory {
	nameLower := strings.ToLower(name)
	displayNameLower := strings.ToLower(job.Name)

	// Check for integration tests
	if strings.Contains(nameLower, "integration") ||
		strings.Contains(displayNameLower, "integration") ||
		strings.Contains(nameLower, "e2e") ||
		strings.Contains(displayNameLower, "e2e") {
		return CategoryIntegration
	}

	// Check for build/docker jobs
	if strings.Contains(nameLower, "build") ||
		strings.Contains(displayNameLower, "build") ||
		strings.Contains(nameLower, "docker") ||
		strings.Contains(displayNameLower, "docker") ||
		strings.Contains(nameLower, "deploy") ||
		strings.Contains(displayNameLower, "deploy") ||
		strings.Contains(nameLower, "publish") ||
		strings.Contains(displayNameLower, "publish") ||
		strings.Contains(nameLower, "release") ||
		strings.Contains(displayNameLower, "release") {
		return CategoryBuild
	}

	// Check for test jobs
	if strings.Contains(nameLower, "test") ||
		strings.Contains(displayNameLower, "test") {
		return CategoryTest
	}

	// Check for quick jobs (lint, format, typecheck)
	if strings.Contains(nameLower, "lint") ||
		strings.Contains(displayNameLower, "lint") ||
		strings.Contains(nameLower, "format") ||
		strings.Contains(displayNameLower, "format") ||
		strings.Contains(nameLower, "type") ||
		strings.Contains(displayNameLower, "type") ||
		strings.Contains(nameLower, "check") ||
		strings.Contains(displayNameLower, "check") ||
		strings.Contains(nameLower, "style") ||
		strings.Contains(displayNameLower, "style") {
		return CategoryQuick
	}

	// Default to quick for unknown jobs
	return CategoryQuick
}

// FilterJobs returns jobs matching the given criteria.
func FilterJobs(jobs map[string]*Job, includeIntegration, includeAll bool) map[string]*Job {
	filtered := make(map[string]*Job)

	for name, job := range jobs {
		category := CategorizeJob(name, job)

		switch category {
		case CategoryQuick, CategoryTest:
			// Always include quick and test jobs
			filtered[name] = job
		case CategoryIntegration:
			// Include integration tests only with flag
			if includeIntegration || includeAll {
				filtered[name] = job
			}
		case CategoryBuild:
			// Include build jobs only with --all
			if includeAll {
				filtered[name] = job
			}
		}
	}

	return filtered
}

// CollectJobs collects all jobs from multiple workflows.
func CollectJobs(workflows map[string]*Workflow, includeIntegration, includeAll bool) map[string]*JobInfo {
	allJobs := make(map[string]*JobInfo)

	for wfName, wf := range workflows {
		for jobName, job := range wf.Jobs {
			category := CategorizeJob(jobName, job)

			// Apply filtering
			include := false
			switch category {
			case CategoryQuick, CategoryTest:
				include = true
			case CategoryIntegration:
				include = includeIntegration || includeAll
			case CategoryBuild:
				include = includeAll
			}

			if include {
				// Use workflow:job format for disambiguation
				fullName := jobName
				if len(workflows) > 1 {
					fullName = wfName + ":" + jobName
				}

				allJobs[fullName] = &JobInfo{
					Name:     jobName,
					Category: category,
					Workflow: wfName,
				}
			}
		}
	}

	return allJobs
}

// CategoryString returns a human-readable string for a job category.
func CategoryString(cat JobCategory) string {
	switch cat {
	case CategoryQuick:
		return "quick"
	case CategoryTest:
		return "test"
	case CategoryIntegration:
		return "integration"
	case CategoryBuild:
		return "build"
	default:
		return "unknown"
	}
}

// FindJob finds a job by name across all workflows.
// Returns the workflow, job name (within workflow), and job, or nil if not found.
func FindJob(workflows map[string]*Workflow, searchName string) (*Workflow, string, *Job) {
	// Check for workflow:job format
	if idx := strings.Index(searchName, ":"); idx > 0 {
		wfName := searchName[:idx]
		jobName := searchName[idx+1:]
		if wf, ok := workflows[wfName]; ok {
			if job, ok := wf.Jobs[jobName]; ok {
				return wf, jobName, job
			}
		}
		return nil, "", nil
	}

	// Search all workflows for the job name
	for _, wf := range workflows {
		if job, ok := wf.Jobs[searchName]; ok {
			return wf, searchName, job
		}
	}

	return nil, "", nil
}
