package linear

import "time"

// User represents a Linear user.
type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	Active      bool   `json:"active"`
}

// Team represents a Linear team.
type Team struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

// WorkflowState represents an issue workflow state.
type WorkflowState struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Type     string  `json:"type"` // backlog, unstarted, started, completed, canceled
	Color    string  `json:"color"`
	Position float64 `json:"position"`
}

// Project represents a Linear project.
type Project struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	State       string     `json:"state"` // planned, started, paused, completed, canceled
	URL         string     `json:"url"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	StartedAt   *time.Time `json:"startedAt"`
	TargetDate  *string    `json:"targetDate"`
}

// Issue represents a Linear issue.
type Issue struct {
	ID          string         `json:"id"`
	Identifier  string         `json:"identifier"` // e.g., "ENG-123"
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Priority    int            `json:"priority"` // 0=none, 1=urgent, 2=high, 3=normal, 4=low
	URL         string         `json:"url"`
	State       *WorkflowState `json:"state"`
	Assignee    *User          `json:"assignee"`
	Project     *Project       `json:"project"`
	Team        *Team          `json:"team"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	SortOrder   float64        `json:"sortOrder"`
}

// Label represents a Linear label.
type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Attachment represents an issue attachment.
type Attachment struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Subtitle string    `json:"subtitle"`
	IssueID  string    `json:"issueId"`
	CreateAt time.Time `json:"createdAt"`
}

// PageInfo contains pagination information.
type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

// IssueConnection represents a paginated list of issues.
type IssueConnection struct {
	Nodes    []Issue  `json:"nodes"`
	PageInfo PageInfo `json:"pageInfo"`
}

// TeamConnection represents a paginated list of teams.
type TeamConnection struct {
	Nodes    []Team   `json:"nodes"`
	PageInfo PageInfo `json:"pageInfo"`
}

// ProjectConnection represents a paginated list of projects.
type ProjectConnection struct {
	Nodes    []Project `json:"nodes"`
	PageInfo  PageInfo  `json:"pageInfo"`
}

// WorkflowStateConnection represents a paginated list of workflow states.
type WorkflowStateConnection struct {
	Nodes    []WorkflowState `json:"nodes"`
	PageInfo PageInfo        `json:"pageInfo"`
}

// ProjectCreateInput represents input for creating a project.
type ProjectCreateInput struct {
	Name        string   `json:"name"`
	TeamIDs     []string `json:"teamIds"`
	Description string   `json:"description,omitempty"`
	LeadID      string   `json:"leadId,omitempty"`
	MemberIDs   []string `json:"memberIds,omitempty"`
	Priority    int      `json:"priority,omitempty"`
	StatusID    string   `json:"statusId,omitempty"`
}

// ProjectUpdateInput represents input for updating a project.
type ProjectUpdateInput struct {
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	StatusID    string   `json:"statusId,omitempty"`
	LeadID      string   `json:"leadId,omitempty"`
	MemberIDs   []string `json:"memberIds,omitempty"`
}

// IssueCreateInput represents input for creating an issue.
type IssueCreateInput struct {
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	TeamID      string  `json:"teamId"`
	ProjectID   string  `json:"projectId,omitempty"`
	StateID     string  `json:"stateId,omitempty"`
	AssigneeID  string  `json:"assigneeId,omitempty"`
	Priority    int     `json:"priority,omitempty"`
	SortOrder   float64 `json:"sortOrder,omitempty"`
}

// IssueUpdateInput represents input for updating an issue.
type IssueUpdateInput struct {
	Title       string  `json:"title,omitempty"`
	Description string  `json:"description,omitempty"`
	StateID     string  `json:"stateId,omitempty"`
	AssigneeID  string  `json:"assigneeId,omitempty"`
	Priority    int     `json:"priority,omitempty"`
	SortOrder   float64 `json:"sortOrder,omitempty"`
}

// AttachmentCreateInput represents input for creating an attachment.
type AttachmentCreateInput struct {
	IssueID  string `json:"issueId"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Subtitle string `json:"subtitle,omitempty"`
}

// ProjectUpdate represents a Linear project update (status update/note).
type ProjectUpdate struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	Health    string    `json:"health"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ProjectUpdateCreateInput represents input for creating a project update.
type ProjectUpdateCreateInput struct {
	ProjectID string `json:"projectId"`
	Body      string `json:"body"`
	Health    string `json:"health,omitempty"`
}
