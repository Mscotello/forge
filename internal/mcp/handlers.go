package mcp

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/scotello/forge/internal/feature"
)

// callTool dispatches a tool call to the appropriate handler.
func (s *Server) callTool(name string, args map[string]any) (CallToolResult, error) {
	switch name {
	case "feature_list":
		return s.handleFeatureList(args)
	case "feature_status":
		return s.handleFeatureStatus(args)
	case "feature_init":
		return s.handleFeatureInit(args)
	case "feature_doc":
		return s.handleFeatureDoc(args)
	case "phase_list":
		return s.handlePhaseList(args)
	case "phase_add":
		return s.handlePhaseAdd(args)
	case "phase_update":
		return s.handlePhaseUpdate(args)
	case "phase_doc":
		return s.handlePhaseDoc(args)
	case "pr_link":
		return s.handlePRLink(args)
	case "feature_close":
		return s.handleFeatureClose(args)
	case "feature_archive":
		return s.handleFeatureArchive(args)
	default:
		return CallToolResult{}, fmt.Errorf("unknown tool: %s", name)
	}
}

func getString(args map[string]any, key string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func (s *Server) handleFeatureList(args map[string]any) (CallToolResult, error) {
	status := feature.FeatureStatus(getString(args, "status"))
	features, err := s.db.List(status)
	if err != nil {
		return CallToolResult{}, err
	}

	data, _ := json.MarshalIndent(features, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handleFeatureStatus(args map[string]any) (CallToolResult, error) {
	name := getString(args, "name")
	if name == "" {
		return CallToolResult{}, fmt.Errorf("name is required")
	}

	f, err := s.db.GetByName(name)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", name)
	}

	phases, err := s.db.ListPhases(f.ID)
	if err != nil {
		return CallToolResult{}, err
	}

	// Build response with phases and their PRs
	type phaseWithPRs struct {
		Phase feature.Phase `json:"phase"`
		PRs   []feature.PR  `json:"prs"`
	}
	type response struct {
		Feature feature.Feature `json:"feature"`
		Phases  []phaseWithPRs  `json:"phases"`
	}

	resp := response{Feature: *f}
	for _, p := range phases {
		prs, err := s.db.ListPRs(p.ID)
		if err != nil {
			return CallToolResult{}, err
		}
		resp.Phases = append(resp.Phases, phaseWithPRs{Phase: p, PRs: prs})
	}

	data, _ := json.MarshalIndent(resp, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handleFeatureInit(args map[string]any) (CallToolResult, error) {
	name := getString(args, "name")
	description := getString(args, "description")
	branch := getString(args, "branch")
	worktreePath := getString(args, "worktree_path")
	gitRoot := getString(args, "git_root")

	if name == "" || worktreePath == "" || gitRoot == "" {
		return CallToolResult{}, fmt.Errorf("name, worktree_path, and git_root are required")
	}

	// Check if feature already exists
	existing, err := s.db.GetByWorktree(worktreePath)
	if err != nil {
		return CallToolResult{}, err
	}
	if existing != nil {
		return CallToolResult{}, fmt.Errorf("feature %q already active in worktree", existing.Name)
	}

	// Create feature
	f := &feature.Feature{
		Name:         name,
		Description:  description,
		Branch:       branch,
		WorktreePath: worktreePath,
		GitRoot:      gitRoot,
		Status:       feature.FeatureStatusActive,
		CurrentPhase: 1,
	}
	if err := s.db.Create(f); err != nil {
		return CallToolResult{}, err
	}

	// Create initial phase
	phase := &feature.Phase{
		FeatureID:   f.ID,
		Name:        "Initial",
		Description: feature.DefaultInitialPhaseDescription(),
		Status:      feature.PhaseStatusPending,
	}
	if err := s.db.AddPhase(phase); err != nil {
		return CallToolResult{}, err
	}

	data, _ := json.MarshalIndent(f, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handleFeatureDoc(args map[string]any) (CallToolResult, error) {
	name := getString(args, "name")
	if name == "" {
		return CallToolResult{}, fmt.Errorf("name is required")
	}

	f, err := s.db.GetByName(name)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", name)
	}

	phases, err := s.db.ListPhases(f.ID)
	if err != nil {
		return CallToolResult{}, err
	}

	prs, err := s.db.ListPRsForFeature(f.ID)
	if err != nil {
		return CallToolResult{}, err
	}

	markdown := feature.GenerateOverviewMarkdown(f, phases, prs)
	return CallToolResult{
		Content: []ContentBlock{TextContent(markdown)},
	}, nil
}

func (s *Server) handlePhaseList(args map[string]any) (CallToolResult, error) {
	featureName := getString(args, "feature_name")
	if featureName == "" {
		return CallToolResult{}, fmt.Errorf("feature_name is required")
	}

	f, err := s.db.GetByName(featureName)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", featureName)
	}

	phases, err := s.db.ListPhases(f.ID)
	if err != nil {
		return CallToolResult{}, err
	}

	data, _ := json.MarshalIndent(phases, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handlePhaseAdd(args map[string]any) (CallToolResult, error) {
	featureName := getString(args, "feature_name")
	name := getString(args, "name")
	description := getString(args, "description")

	if featureName == "" || name == "" {
		return CallToolResult{}, fmt.Errorf("feature_name and name are required")
	}

	f, err := s.db.GetByName(featureName)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", featureName)
	}

	phase := &feature.Phase{
		FeatureID:   f.ID,
		Name:        name,
		Description: description,
		Status:      feature.PhaseStatusPending,
	}
	if err := s.db.AddPhase(phase); err != nil {
		return CallToolResult{}, err
	}

	data, _ := json.MarshalIndent(phase, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handlePhaseUpdate(args map[string]any) (CallToolResult, error) {
	featureName := getString(args, "feature_name")
	phaseNumStr := getString(args, "phase_number")
	status := getString(args, "status")

	if featureName == "" || phaseNumStr == "" || status == "" {
		return CallToolResult{}, fmt.Errorf("feature_name, phase_number, and status are required")
	}

	phaseNum, err := strconv.Atoi(phaseNumStr)
	if err != nil {
		return CallToolResult{}, fmt.Errorf("invalid phase_number: %w", err)
	}

	f, err := s.db.GetByName(featureName)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", featureName)
	}

	phaseStatus := feature.PhaseStatus(status)
	if err := s.db.UpdatePhaseStatus(f.ID, phaseNum, phaseStatus); err != nil {
		return CallToolResult{}, err
	}

	return CallToolResult{
		Content: []ContentBlock{TextContent(fmt.Sprintf("Updated phase %d to %s", phaseNum, status))},
	}, nil
}

func (s *Server) handlePhaseDoc(args map[string]any) (CallToolResult, error) {
	featureName := getString(args, "feature_name")
	phaseNumStr := getString(args, "phase_number")

	if featureName == "" || phaseNumStr == "" {
		return CallToolResult{}, fmt.Errorf("feature_name and phase_number are required")
	}

	phaseNum, err := strconv.Atoi(phaseNumStr)
	if err != nil {
		return CallToolResult{}, fmt.Errorf("invalid phase_number: %w", err)
	}

	f, err := s.db.GetByName(featureName)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", featureName)
	}

	phase, err := s.db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return CallToolResult{}, err
	}
	if phase == nil {
		return CallToolResult{}, fmt.Errorf("phase %d not found", phaseNum)
	}

	prs, err := s.db.ListPRs(phase.ID)
	if err != nil {
		return CallToolResult{}, err
	}

	markdown := feature.GeneratePhaseMarkdown(phase, prs)
	return CallToolResult{
		Content: []ContentBlock{TextContent(markdown)},
	}, nil
}

func (s *Server) handlePRLink(args map[string]any) (CallToolResult, error) {
	featureName := getString(args, "feature_name")
	phaseNumStr := getString(args, "phase_number")
	url := getString(args, "url")
	title := getString(args, "title")

	if featureName == "" || phaseNumStr == "" || url == "" {
		return CallToolResult{}, fmt.Errorf("feature_name, phase_number, and url are required")
	}

	phaseNum, err := strconv.Atoi(phaseNumStr)
	if err != nil {
		return CallToolResult{}, fmt.Errorf("invalid phase_number: %w", err)
	}

	f, err := s.db.GetByName(featureName)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", featureName)
	}

	phase, err := s.db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return CallToolResult{}, err
	}
	if phase == nil {
		return CallToolResult{}, fmt.Errorf("phase %d not found", phaseNum)
	}

	pr := &feature.PR{
		PhaseID: phase.ID,
		URL:     url,
		Title:   title,
		Status:  feature.PRStatusOpen,
	}
	if err := s.db.LinkPR(pr); err != nil {
		return CallToolResult{}, err
	}

	data, _ := json.MarshalIndent(pr, "", "  ")
	return CallToolResult{
		Content: []ContentBlock{TextContent(string(data))},
	}, nil
}

func (s *Server) handleFeatureClose(args map[string]any) (CallToolResult, error) {
	name := getString(args, "name")
	if name == "" {
		return CallToolResult{}, fmt.Errorf("name is required")
	}

	f, err := s.db.GetByName(name)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", name)
	}

	if err := s.db.CloseFeature(f.ID); err != nil {
		return CallToolResult{}, err
	}

	return CallToolResult{
		Content: []ContentBlock{TextContent(fmt.Sprintf("Closed feature %q", name))},
	}, nil
}

func (s *Server) handleFeatureArchive(args map[string]any) (CallToolResult, error) {
	name := getString(args, "name")
	if name == "" {
		return CallToolResult{}, fmt.Errorf("name is required")
	}

	f, err := s.db.GetByName(name)
	if err != nil {
		return CallToolResult{}, err
	}
	if f == nil {
		return CallToolResult{}, fmt.Errorf("feature not found: %s", name)
	}

	if err := s.db.ArchiveFeature(f.ID); err != nil {
		return CallToolResult{}, err
	}

	return CallToolResult{
		Content: []ContentBlock{TextContent(fmt.Sprintf("Archived feature %q", name))},
	}, nil
}
