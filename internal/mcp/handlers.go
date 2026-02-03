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
	case "forge_help":
		return s.handleForgeHelp(args)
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

const forgeHelpDoc = `# Forge Feature Tracking

Track multi-phase feature development with phases and PR links.

## Available Tools

- forge_help - This documentation
- feature_list - List all features (filter by status: active, completed, archived)
- feature_status - Get feature details as JSON
- feature_doc - Get feature overview as markdown
- feature_init - Initialize a new feature
- feature_close - Mark feature as completed
- feature_archive - Archive a completed feature
- phase_list - List phases for a feature
- phase_add - Add a new phase
- phase_update - Update phase status (pending, in_progress, review, merged)
- phase_doc - Get phase details as markdown
- pr_link - Link a PR to a phase

## Writing Good Phase Descriptions

Phase descriptions should enable agents to implement the phase WITHOUT additional context.
This is critical for maintaining continuity across sessions.

### What to Include

1. **Files to create/modify** - Include full paths
2. **Step-by-step implementation plan** - Numbered steps
3. **Code patterns or signatures** - Function names, types, interfaces
4. **Dependencies** - What must be complete from earlier phases
5. **Test/verification steps** - How to verify the phase works

### Example Phase Description

` + "```" + `markdown
### Files to modify:
- internal/auth/jwt.go - Add ValidateToken function
- cmd/server.go - Add auth middleware to router

### Implementation:
1. Create ValidateToken(token string) (*Claims, error)
2. Create AuthMiddleware using ValidateToken
3. Wire middleware into router before protected routes

### Dependencies:
- Phase 1 must be complete (user model exists)

### Test:
go test ./internal/auth/...
curl -H "Authorization: Bearer <token>" localhost:8080/api/protected
` + "```" + `

### Tips

- Write as if explaining to someone unfamiliar with the codebase
- Include enough detail that you could implement it with no memory of previous work
- Use markdown formatting for readability
- Reference specific function/type names where possible

## Workflow

1. Initialize: feature_init with name, worktree_path, git_root
2. Add phases: phase_add with detailed descriptions
3. Work on phase: phase_update status to "in_progress"
4. Create PR: pr_link to associate PR with phase
5. After merge: phase_update status to "merged"
6. Complete: feature_close when all phases done
7. Archive: feature_archive to hide from default list
`

func (s *Server) handleForgeHelp(args map[string]any) (CallToolResult, error) {
	return CallToolResult{
		Content: []ContentBlock{TextContent(forgeHelpDoc)},
	}, nil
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
