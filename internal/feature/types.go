package feature

import "time"

// FeatureStatus represents the status of a feature.
type FeatureStatus string

const (
	FeatureStatusActive    FeatureStatus = "active"
	FeatureStatusCompleted FeatureStatus = "completed"
	FeatureStatusArchived  FeatureStatus = "archived"
)

// PhaseStatus represents the status of a phase.
type PhaseStatus string

const (
	PhaseStatusPending    PhaseStatus = "pending"
	PhaseStatusInProgress PhaseStatus = "in_progress"
	PhaseStatusReview     PhaseStatus = "review"
	PhaseStatusMerged     PhaseStatus = "merged"
)

// PRStatus represents the status of a PR.
type PRStatus string

const (
	PRStatusOpen   PRStatus = "open"
	PRStatusMerged PRStatus = "merged"
	PRStatusClosed PRStatus = "closed"
)

// NoteCategory represents the category of a note.
type NoteCategory string

const (
	NoteCategoryContext  NoteCategory = "context"   // Background information, requirements
	NoteCategoryLearning NoteCategory = "learning"  // Things discovered during implementation
	NoteCategoryClaudeMD NoteCategory = "claude-md" // Content to add to CLAUDE.md
	NoteCategoryDecision NoteCategory = "decision"  // Architectural/design decisions
)

// Feature represents a multi-phase feature being tracked.
type Feature struct {
	ID           int64         `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Branch       string        `json:"branch"`
	WorktreePath string        `json:"worktree_path"`
	GitRoot      string        `json:"git_root"`
	Status       FeatureStatus `json:"status"`
	CurrentPhase int           `json:"current_phase"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	ClosedAt     *time.Time    `json:"closed_at,omitempty"`

	// Linear integration fields
	LinearProjectID string     `json:"linear_project_id,omitempty"`
	LinearSynced    bool       `json:"linear_synced"`
	LinearSyncedAt  *time.Time `json:"linear_synced_at,omitempty"`
}

// Phase represents a phase within a feature.
type Phase struct {
	ID          int64       `json:"id"`
	FeatureID   int64       `json:"feature_id"`
	PhaseNumber int         `json:"phase_number"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Status      PhaseStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`

	// Linear integration fields
	LinearIssueID string `json:"linear_issue_id,omitempty"`
	LinearSynced  bool   `json:"linear_synced"`
}

// PR represents a pull request linked to a phase.
type PR struct {
	ID        int64     `json:"id"`
	PhaseID   int64     `json:"phase_id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Status    PRStatus  `json:"status"`
	PRNumber  int       `json:"pr_number"`
	CreatedAt time.Time `json:"created_at"`
}

// FeatureWithPhases combines a feature with its phases for display.
type FeatureWithPhases struct {
	Feature Feature `json:"feature"`
	Phases  []Phase `json:"phases"`
}

// PhaseWithPRs combines a phase with its linked PRs for display.
type PhaseWithPRs struct {
	Phase Phase `json:"phase"`
	PRs   []PR  `json:"prs"`
}

// Note represents a note attached to a feature for context/learnings.
type Note struct {
	ID              int64        `json:"id"`
	FeatureID       int64        `json:"feature_id"`
	Content         string       `json:"content"`
	Category        NoteCategory `json:"category"`
	LinearCommentID string       `json:"linear_comment_id,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}
