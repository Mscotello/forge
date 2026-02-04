package linear

import (
	"context"
	"fmt"
	"net/http"

	"github.com/machinebox/graphql"
)

const (
	// DefaultEndpoint is the Linear GraphQL API endpoint.
	DefaultEndpoint = "https://api.linear.app/graphql"
)

// authTransport is an http.RoundTripper that adds the Authorization header.
type authTransport struct {
	apiKey    string
	transport http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", t.apiKey)
	return t.transport.RoundTrip(req)
}

// Client is a Linear API client.
type Client struct {
	client *graphql.Client
	apiKey string
}

// NewClient creates a new Linear API client with the given API key.
func NewClient(apiKey string) *Client {
	httpClient := &http.Client{
		Transport: &authTransport{
			apiKey:    apiKey,
			transport: http.DefaultTransport,
		},
	}

	client := graphql.NewClient(DefaultEndpoint, graphql.WithHTTPClient(httpClient))
	client.Log = func(s string) {} // Disable logging

	return &Client{
		client: client,
		apiKey: apiKey,
	}
}

// do executes a GraphQL request with authentication.
func (c *Client) do(ctx context.Context, req *graphql.Request, resp any) error {
	if err := c.client.Run(ctx, req, resp); err != nil {
		return fmt.Errorf("graphql request failed: %w", err)
	}
	return nil
}

// WithHTTPClient sets a custom HTTP client for the Linear client.
func (c *Client) WithHTTPClient(httpClient *http.Client) *Client {
	c.client = graphql.NewClient(DefaultEndpoint, graphql.WithHTTPClient(httpClient))
	return c
}

// GetViewer returns the authenticated user.
func (c *Client) GetViewer(ctx context.Context) (*User, error) {
	req := graphql.NewRequest(queryViewer)

	var resp struct {
		Viewer User `json:"viewer"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Viewer, nil
}

// GetTeams returns all teams the authenticated user has access to.
func (c *Client) GetTeams(ctx context.Context) ([]Team, error) {
	req := graphql.NewRequest(queryTeams)

	var resp struct {
		Teams TeamConnection `json:"teams"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return resp.Teams.Nodes, nil
}

// GetTeam returns a team by ID.
func (c *Client) GetTeam(ctx context.Context, id string) (*Team, error) {
	req := graphql.NewRequest(queryTeam)
	req.Var("id", id)

	var resp struct {
		Team Team `json:"team"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Team, nil
}

// GetWorkflowStates returns all workflow states for a team.
func (c *Client) GetWorkflowStates(ctx context.Context, teamID string) ([]WorkflowState, error) {
	req := graphql.NewRequest(queryWorkflowStates)
	req.Var("teamId", teamID)

	var resp struct {
		WorkflowStates WorkflowStateConnection `json:"workflowStates"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return resp.WorkflowStates.Nodes, nil
}

// GetIssue returns an issue by ID.
func (c *Client) GetIssue(ctx context.Context, id string) (*Issue, error) {
	req := graphql.NewRequest(queryIssue)
	req.Var("id", id)

	var resp struct {
		Issue Issue `json:"issue"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Issue, nil
}

// GetProject returns a project by ID.
func (c *Client) GetProject(ctx context.Context, id string) (*Project, error) {
	req := graphql.NewRequest(queryProject)
	req.Var("id", id)

	var resp struct {
		Project Project `json:"project"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Project, nil
}

// GetProjectIssues returns all issues for a project.
func (c *Client) GetProjectIssues(ctx context.Context, projectID string) ([]Issue, error) {
	req := graphql.NewRequest(queryProjectIssues)
	req.Var("projectId", projectID)

	var resp struct {
		Project struct {
			Issues IssueConnection `json:"issues"`
		} `json:"project"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	return resp.Project.Issues.Nodes, nil
}

// CreateProject creates a new project.
func (c *Client) CreateProject(ctx context.Context, input ProjectCreateInput) (*Project, error) {
	req := graphql.NewRequest(mutationCreateProject)
	req.Var("input", input)

	var resp struct {
		ProjectCreate struct {
			Success bool    `json:"success"`
			Project Project `json:"project"`
		} `json:"projectCreate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.ProjectCreate.Success {
		return nil, fmt.Errorf("failed to create project")
	}
	return &resp.ProjectCreate.Project, nil
}

// UpdateProject updates a project.
func (c *Client) UpdateProject(ctx context.Context, id string, input ProjectUpdateInput) (*Project, error) {
	req := graphql.NewRequest(mutationUpdateProject)
	req.Var("id", id)
	req.Var("input", input)

	var resp struct {
		ProjectUpdate struct {
			Success bool    `json:"success"`
			Project Project `json:"project"`
		} `json:"projectUpdate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.ProjectUpdate.Success {
		return nil, fmt.Errorf("failed to update project")
	}
	return &resp.ProjectUpdate.Project, nil
}

// CreateIssue creates a new issue.
func (c *Client) CreateIssue(ctx context.Context, input IssueCreateInput) (*Issue, error) {
	req := graphql.NewRequest(mutationCreateIssue)
	req.Var("input", input)

	var resp struct {
		IssueCreate struct {
			Success bool  `json:"success"`
			Issue   Issue `json:"issue"`
		} `json:"issueCreate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.IssueCreate.Success {
		return nil, fmt.Errorf("failed to create issue")
	}
	return &resp.IssueCreate.Issue, nil
}

// UpdateIssue updates an issue.
func (c *Client) UpdateIssue(ctx context.Context, id string, input IssueUpdateInput) (*Issue, error) {
	req := graphql.NewRequest(mutationUpdateIssue)
	req.Var("id", id)
	req.Var("input", input)

	var resp struct {
		IssueUpdate struct {
			Success bool  `json:"success"`
			Issue   Issue `json:"issue"`
		} `json:"issueUpdate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.IssueUpdate.Success {
		return nil, fmt.Errorf("failed to update issue")
	}
	return &resp.IssueUpdate.Issue, nil
}

// CreateAttachment creates an attachment on an issue.
func (c *Client) CreateAttachment(ctx context.Context, input AttachmentCreateInput) (*Attachment, error) {
	req := graphql.NewRequest(mutationCreateAttachment)
	req.Var("input", input)

	var resp struct {
		AttachmentCreate struct {
			Success    bool       `json:"success"`
			Attachment Attachment `json:"attachment"`
		} `json:"attachmentCreate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.AttachmentCreate.Success {
		return nil, fmt.Errorf("failed to create attachment")
	}
	return &resp.AttachmentCreate.Attachment, nil
}

// CreateProjectUpdate creates a project update (status note).
func (c *Client) CreateProjectUpdate(ctx context.Context, input ProjectUpdateCreateInput) (*ProjectUpdate, error) {
	req := graphql.NewRequest(mutationCreateProjectUpdate)
	req.Var("input", input)

	var resp struct {
		ProjectUpdateCreate struct {
			Success       bool          `json:"success"`
			ProjectUpdate ProjectUpdate `json:"projectUpdate"`
		} `json:"projectUpdateCreate"`
	}
	if err := c.do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if !resp.ProjectUpdateCreate.Success {
		return nil, fmt.Errorf("failed to create project update")
	}
	return &resp.ProjectUpdateCreate.ProjectUpdate, nil
}
