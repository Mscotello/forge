package linear

import (
	"context"
	"fmt"
	"time"

	"github.com/Mscotello/forge/internal/feature"
)

// SyncResult contains the results of a sync operation.
type SyncResult struct {
	FeatureName    string   `json:"feature_name"`
	ProjectID      string   `json:"project_id,omitempty"`
	ProjectURL     string   `json:"project_url,omitempty"`
	ProjectCreated bool     `json:"project_created,omitempty"`
	ProjectUpdated bool     `json:"project_updated,omitempty"`
	IssuesCreated  int      `json:"issues_created"`
	IssuesUpdated  int      `json:"issues_updated"`
	PRsLinked      int      `json:"prs_linked"`
	NotesSynced    int      `json:"notes_synced"`
	Errors         []string `json:"errors,omitempty"`
}

// Syncer handles synchronization between forge and Linear.
type Syncer struct {
	client         *Client
	db             *feature.DB
	teamID         string
	userID         string
	workflowStates []WorkflowState
}

// NewSyncer creates a new Syncer with the given client, database, and team ID.
func NewSyncer(client *Client, db *feature.DB, teamID string) *Syncer {
	return &Syncer{
		client: client,
		db:     db,
		teamID: teamID,
	}
}

// NewSyncerFromConfig creates a Syncer using the global configuration.
func NewSyncerFromConfig(db *feature.DB) (*Syncer, error) {
	client, err := ClientFromConfig()
	if err != nil {
		return nil, err
	}

	teamID, err := TeamIDFromConfig()
	if err != nil {
		return nil, err
	}

	return NewSyncer(client, db, teamID), nil
}

// ensureInitialized fetches and caches workflow states and current user.
func (s *Syncer) ensureInitialized(ctx context.Context) error {
	if s.workflowStates != nil && s.userID != "" {
		return nil
	}

	// Fetch current user for assignee
	if s.userID == "" {
		user, err := s.client.GetViewer(ctx)
		if err != nil {
			return fmt.Errorf("fetching current user: %w", err)
		}
		s.userID = user.ID
	}

	// Fetch workflow states
	if s.workflowStates == nil {
		states, err := s.client.GetWorkflowStates(ctx, s.teamID)
		if err != nil {
			return fmt.Errorf("fetching workflow states: %w", err)
		}
		s.workflowStates = states
	}

	return nil
}

// SyncFeature syncs a single feature to Linear.
// Creates a project if not linked, updates if already linked.
// Also syncs all phases as issues.
func (s *Syncer) SyncFeature(ctx context.Context, f *feature.Feature) (*SyncResult, error) {
	result := &SyncResult{
		FeatureName: f.Name,
	}

	// Ensure we have workflow states and user ID
	if err := s.ensureInitialized(ctx); err != nil {
		return nil, err
	}

	// Sync or create the project
	if f.LinearProjectID == "" {
		// Create new project
		project, err := s.createProject(ctx, f)
		if err != nil {
			return nil, fmt.Errorf("creating project: %w", err)
		}
		result.ProjectID = project.ID
		result.ProjectURL = project.URL
		result.ProjectCreated = true
	} else {
		// Update existing project
		project, err := s.updateProject(ctx, f)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("updating project: %v", err))
		} else {
			result.ProjectID = project.ID
			result.ProjectURL = project.URL
			result.ProjectUpdated = true
		}
	}

	// Sync phases as issues
	phases, err := s.db.ListPhases(f.ID)
	if err != nil {
		return nil, fmt.Errorf("listing phases: %w", err)
	}

	for _, phase := range phases {
		created, err := s.syncPhase(ctx, &phase, f.LinearProjectID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("syncing phase %d: %v", phase.PhaseNumber, err))
			continue
		}
		if created {
			result.IssuesCreated++
		} else {
			result.IssuesUpdated++
		}

		// Sync PRs as attachments
		prs, err := s.db.ListPRs(phase.ID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("listing PRs for phase %d: %v", phase.PhaseNumber, err))
			continue
		}

		for _, pr := range prs {
			if phase.LinearIssueID != "" {
				if err := s.syncPR(ctx, &pr, phase.LinearIssueID); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("syncing PR %s: %v", pr.URL, err))
				} else {
					result.PRsLinked++
				}
			}
		}
	}

	// Sync notes as project updates
	if f.LinearProjectID != "" {
		notes, err := s.db.ListUnsyncedNotes(f.ID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("listing unsynced notes: %v", err))
		} else {
			for _, note := range notes {
				if err := s.syncNote(ctx, &note, f.LinearProjectID); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("syncing note %d: %v", note.ID, err))
				} else {
					result.NotesSynced++
				}
			}
		}
	}

	// Mark feature as synced
	if err := s.db.SetLinearSynced(f.ID, true); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("marking feature synced: %v", err))
	}

	return result, nil
}

// createProject creates a new Linear project for a feature.
func (s *Syncer) createProject(ctx context.Context, f *feature.Feature) (*Project, error) {
	input := FeatureToProjectInput(f, s.teamID, s.userID)

	project, err := s.client.CreateProject(ctx, input)
	if err != nil {
		return nil, err
	}

	// Save the project ID to the feature
	if err := s.db.SetLinearProjectID(f.ID, project.ID); err != nil {
		return nil, fmt.Errorf("saving project ID: %w", err)
	}
	f.LinearProjectID = project.ID

	return project, nil
}

// updateProject updates an existing Linear project from a feature.
func (s *Syncer) updateProject(ctx context.Context, f *feature.Feature) (*Project, error) {
	input := FeatureToProjectUpdateInput(f)
	return s.client.UpdateProject(ctx, f.LinearProjectID, input)
}

// syncPhase syncs a phase to Linear as an issue.
// Returns true if the issue was created, false if updated.
func (s *Syncer) syncPhase(ctx context.Context, p *feature.Phase, projectID string) (bool, error) {
	if p.LinearIssueID == "" {
		// Create new issue
		input := PhaseToIssueInput(p, s.teamID, projectID, s.userID, s.workflowStates)
		issue, err := s.client.CreateIssue(ctx, input)
		if err != nil {
			return false, err
		}

		// Save the issue ID to the phase
		if err := s.db.SetLinearIssueID(p.ID, issue.ID); err != nil {
			return false, fmt.Errorf("saving issue ID: %w", err)
		}
		p.LinearIssueID = issue.ID

		if err := s.db.SetPhaseSynced(p.ID, true); err != nil {
			return true, fmt.Errorf("marking phase synced: %w", err)
		}

		return true, nil
	}

	// Update existing issue
	input := PhaseToIssueUpdateInput(p, s.workflowStates)
	_, err := s.client.UpdateIssue(ctx, p.LinearIssueID, input)
	if err != nil {
		return false, err
	}

	if err := s.db.SetPhaseSynced(p.ID, true); err != nil {
		return false, fmt.Errorf("marking phase synced: %w", err)
	}

	return false, nil
}

// syncPR syncs a PR as an attachment to a Linear issue.
func (s *Syncer) syncPR(ctx context.Context, pr *feature.PR, issueID string) error {
	input := PRToAttachmentInput(pr, issueID)
	_, err := s.client.CreateAttachment(ctx, input)
	return err
}

// syncNote syncs a note as a project update to Linear.
func (s *Syncer) syncNote(ctx context.Context, note *feature.Note, projectID string) error {
	input := NoteToProjectUpdateInput(note, projectID)
	update, err := s.client.CreateProjectUpdate(ctx, input)
	if err != nil {
		return err
	}

	// Store the Linear comment ID back to the note
	if err := s.db.SetLinearCommentID(note.ID, update.ID); err != nil {
		return fmt.Errorf("saving project update ID: %w", err)
	}

	return nil
}

// PullFeature pulls updates from Linear for a feature.
func (s *Syncer) PullFeature(ctx context.Context, f *feature.Feature) error {
	if f.LinearProjectID == "" {
		return fmt.Errorf("feature not linked to Linear")
	}

	// Fetch project from Linear
	project, err := s.client.GetProject(ctx, f.LinearProjectID)
	if err != nil {
		return fmt.Errorf("fetching project: %w", err)
	}

	// Update feature from project
	ProjectToFeatureUpdate(project, f)
	if err := s.db.Update(f); err != nil {
		return fmt.Errorf("updating feature: %w", err)
	}

	// Fetch issues from Linear
	issues, err := s.client.GetProjectIssues(ctx, f.LinearProjectID)
	if err != nil {
		return fmt.Errorf("fetching issues: %w", err)
	}

	// Update phases from issues
	for _, issue := range issues {
		phase, err := s.db.GetPhaseByLinearIssueID(issue.ID)
		if err != nil {
			continue
		}
		if phase == nil {
			// Issue exists in Linear but not locally - could create a new phase
			continue
		}

		IssueToPhaseUpdate(&issue, phase)
		if err := s.db.UpdatePhase(phase); err != nil {
			continue
		}
	}

	// Mark as synced
	now := time.Now()
	f.LinearSyncedAt = &now
	return s.db.SetLinearSynced(f.ID, true)
}

// LinkFeature links an existing Linear project to a feature.
func (s *Syncer) LinkFeature(ctx context.Context, f *feature.Feature, projectID string) error {
	// Verify the project exists
	project, err := s.client.GetProject(ctx, projectID)
	if err != nil {
		return fmt.Errorf("fetching project: %w", err)
	}

	// Save the project ID
	if err := s.db.SetLinearProjectID(f.ID, project.ID); err != nil {
		return fmt.Errorf("saving project ID: %w", err)
	}

	return nil
}

// UnlinkFeature removes the Linear association from a feature.
func (s *Syncer) UnlinkFeature(ctx context.Context, f *feature.Feature) error {
	if err := s.db.SetLinearProjectID(f.ID, ""); err != nil {
		return fmt.Errorf("clearing project ID: %w", err)
	}
	if err := s.db.SetLinearSynced(f.ID, false); err != nil {
		return fmt.Errorf("clearing sync status: %w", err)
	}

	// Clear issue IDs from phases
	phases, err := s.db.ListPhases(f.ID)
	if err != nil {
		return fmt.Errorf("listing phases: %w", err)
	}

	for _, phase := range phases {
		if err := s.db.SetLinearIssueID(phase.ID, ""); err != nil {
			continue
		}
		if err := s.db.SetPhaseSynced(phase.ID, false); err != nil {
			continue
		}
	}

	return nil
}
