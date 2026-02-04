package linear

import (
	"github.com/Mscotello/forge/internal/feature"
)

// Status mapping between forge PhaseStatus and Linear WorkflowState types.
// Linear workflow state types: backlog, unstarted, started, completed, canceled
var phaseStatusToLinearType = map[feature.PhaseStatus]string{
	feature.PhaseStatusPending:    "unstarted",
	feature.PhaseStatusInProgress: "started",
	feature.PhaseStatusReview:     "started", // Review is also "started" in Linear
	feature.PhaseStatusMerged:     "completed",
}

var linearTypeToPhaseStatus = map[string]feature.PhaseStatus{
	"backlog":   feature.PhaseStatusPending,
	"unstarted": feature.PhaseStatusPending,
	"started":   feature.PhaseStatusInProgress,
	"completed": feature.PhaseStatusMerged,
	"canceled":  feature.PhaseStatusMerged, // Treat canceled as merged (done)
}

// FeatureToProjectInput converts a forge Feature to a Linear ProjectCreateInput.
func FeatureToProjectInput(f *feature.Feature, teamID, userID string) ProjectCreateInput {
	return ProjectCreateInput{
		Name:        f.Name,
		TeamIDs:     []string{teamID},
		Description: f.Description,
		LeadID:      userID,
		MemberIDs:   []string{userID},
	}
}

// FeatureToProjectUpdateInput converts a forge Feature to a Linear ProjectUpdateInput.
func FeatureToProjectUpdateInput(f *feature.Feature) ProjectUpdateInput {
	return ProjectUpdateInput{
		Name:        f.Name,
		Description: f.Description,
	}
}

// ProjectToFeatureUpdate updates a Feature with data from a Linear Project.
// Does not overwrite local fields like WorktreePath, GitRoot, Branch.
func ProjectToFeatureUpdate(p *Project, f *feature.Feature) {
	f.Name = p.Name
	f.Description = p.Description

	switch p.State {
	case "planned", "backlog":
		f.Status = feature.FeatureStatusActive
	case "started", "paused":
		f.Status = feature.FeatureStatusActive
	case "completed":
		f.Status = feature.FeatureStatusCompleted
	case "canceled":
		f.Status = feature.FeatureStatusArchived
	}
}

// PhaseToIssueInput converts a forge Phase to a Linear IssueCreateInput.
func PhaseToIssueInput(p *feature.Phase, teamID, projectID, assigneeID string, states []WorkflowState) IssueCreateInput {
	input := IssueCreateInput{
		Title:       p.Name,
		Description: p.Description,
		TeamID:      teamID,
		ProjectID:   projectID,
		AssigneeID:  assigneeID,
		SortOrder:   float64(p.PhaseNumber),
	}

	// Find the appropriate workflow state
	targetType := phaseStatusToLinearType[p.Status]
	for _, state := range states {
		if state.Type == targetType {
			input.StateID = state.ID
			break
		}
	}

	return input
}

// PhaseToIssueUpdateInput converts a forge Phase to a Linear IssueUpdateInput.
func PhaseToIssueUpdateInput(p *feature.Phase, states []WorkflowState) IssueUpdateInput {
	input := IssueUpdateInput{
		Title:       p.Name,
		Description: p.Description,
		SortOrder:   float64(p.PhaseNumber),
	}

	// Find the appropriate workflow state
	targetType := phaseStatusToLinearType[p.Status]
	for _, state := range states {
		if state.Type == targetType {
			input.StateID = state.ID
			break
		}
	}

	return input
}

// IssueToPhaseUpdate updates a Phase with data from a Linear Issue.
func IssueToPhaseUpdate(i *Issue, p *feature.Phase) {
	p.Name = i.Title
	p.Description = i.Description

	if i.State != nil {
		if status, ok := linearTypeToPhaseStatus[i.State.Type]; ok {
			p.Status = status
		}
	}
}

// FindWorkflowState finds a workflow state by type from a list.
func FindWorkflowState(states []WorkflowState, stateType string) *WorkflowState {
	for _, state := range states {
		if state.Type == stateType {
			return &state
		}
	}
	return nil
}

// FindWorkflowStateByName finds a workflow state by name from a list.
func FindWorkflowStateByName(states []WorkflowState, name string) *WorkflowState {
	for _, state := range states {
		if state.Name == name {
			return &state
		}
	}
	return nil
}

// PRToAttachmentInput converts a forge PR to a Linear AttachmentCreateInput.
func PRToAttachmentInput(pr *feature.PR, issueID string) AttachmentCreateInput {
	title := pr.Title
	if title == "" {
		title = pr.URL
	}

	subtitle := ""
	if pr.PRNumber > 0 {
		subtitle = "Pull Request"
	}

	return AttachmentCreateInput{
		IssueID:  issueID,
		Title:    title,
		URL:      pr.URL,
		Subtitle: subtitle,
	}
}

// NoteToProjectUpdateInput converts a forge Note to a Linear ProjectUpdateCreateInput.
func NoteToProjectUpdateInput(note *feature.Note, projectID string) ProjectUpdateCreateInput {
	// Format the note with category marker
	body := "**[forge-note: " + string(note.Category) + "]**\n\n" +
		note.Content + "\n\n---\n_Added via forge feature tracking_"

	return ProjectUpdateCreateInput{
		ProjectID: projectID,
		Body:      body,
	}
}
