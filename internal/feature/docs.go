package feature

import (
	"fmt"
	"strings"
	"time"
)

// GenerateOverviewMarkdown generates the feature overview as markdown.
func GenerateOverviewMarkdown(f *Feature, phases []Phase, prs []PR) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Feature: %s\n\n", f.Name))
	sb.WriteString(fmt.Sprintf("**Status:** %s\n", f.Status))
	if f.Branch != "" {
		sb.WriteString(fmt.Sprintf("**Branch:** %s\n", f.Branch))
	}
	sb.WriteString(fmt.Sprintf("**Current Phase:** %d\n", f.CurrentPhase))
	sb.WriteString(fmt.Sprintf("**Created:** %s\n", f.CreatedAt.Format("2006-01-02")))
	if f.ClosedAt != nil {
		sb.WriteString(fmt.Sprintf("**Closed:** %s\n", f.ClosedAt.Format("2006-01-02")))
	}
	sb.WriteString("\n")

	if f.Description != "" {
		sb.WriteString("## Description\n\n")
		sb.WriteString(f.Description)
		sb.WriteString("\n\n")
	}

	sb.WriteString("## Phases\n\n")
	sb.WriteString("| # | Name | Status | PRs |\n")
	sb.WriteString("|---|------|--------|-----|\n")

	// Build a map of phase ID to PRs
	prsByPhase := make(map[int64][]PR)
	for _, pr := range prs {
		prsByPhase[pr.PhaseID] = append(prsByPhase[pr.PhaseID], pr)
	}

	for _, p := range phases {
		marker := ""
		if p.PhaseNumber == f.CurrentPhase {
			marker = " *"
		}

		prLinks := "-"
		if phasePRs, ok := prsByPhase[p.ID]; ok && len(phasePRs) > 0 {
			var links []string
			for _, pr := range phasePRs {
				if pr.PRNumber > 0 {
					links = append(links, fmt.Sprintf("#%d", pr.PRNumber))
				}
			}
			if len(links) > 0 {
				prLinks = strings.Join(links, ", ")
			}
		}

		sb.WriteString(fmt.Sprintf("| %d%s | %s | %s | %s |\n", p.PhaseNumber, marker, p.Name, p.Status, prLinks))
	}

	return sb.String()
}

// GeneratePhaseMarkdown generates a phase document as markdown.
func GeneratePhaseMarkdown(p *Phase, prs []PR) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Phase %d: %s\n\n", p.PhaseNumber, p.Name))
	sb.WriteString(fmt.Sprintf("**Status:** %s\n", p.Status))
	sb.WriteString(fmt.Sprintf("**Created:** %s\n", p.CreatedAt.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("**Updated:** %s\n", p.UpdatedAt.Format("2006-01-02")))
	sb.WriteString("\n")

	if p.Description != "" {
		sb.WriteString("## Description\n\n")
		sb.WriteString(p.Description)
		sb.WriteString("\n\n")
	}

	if len(prs) > 0 {
		sb.WriteString("## Pull Requests\n\n")
		for _, pr := range prs {
			status := string(pr.Status)
			title := pr.Title
			if title == "" {
				title = pr.URL
			}
			sb.WriteString(fmt.Sprintf("- [#%d](%s) - %s (%s)\n", pr.PRNumber, pr.URL, title, status))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// GenerateStatusSummary generates a short status summary.
func GenerateStatusSummary(f *Feature, phases []Phase) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Feature: %s [%s]\n", f.Name, f.Status))
	sb.WriteString(fmt.Sprintf("Current Phase: %d of %d\n", f.CurrentPhase, len(phases)))

	if len(phases) > 0 {
		sb.WriteString("\nPhases:\n")
		for _, p := range phases {
			marker := "  "
			if p.PhaseNumber == f.CurrentPhase {
				marker = "* "
			}
			sb.WriteString(fmt.Sprintf("%s%d. %s [%s]\n", marker, p.PhaseNumber, p.Name, p.Status))
		}
	}

	return sb.String()
}

// DefaultInitialPhaseDescription returns default description for initial phase.
func DefaultInitialPhaseDescription() string {
	return fmt.Sprintf("Initial phase created on %s.", time.Now().Format("2006-01-02"))
}
