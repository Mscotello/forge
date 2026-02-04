package mcp

// defineTools returns the list of available MCP tools.
func (s *Server) defineTools() []Tool {
	return []Tool{
		{
			Name:        "forge_help",
			Description: "Get usage documentation for forge feature tracking tools, including best practices for writing phase descriptions",
			InputSchema: JSONSchema{
				Type:       "object",
				Properties: map[string]Property{},
			},
		},
		{
			Name:        "feature_list",
			Description: "List all tracked features across all worktrees",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"status": {
						Type:        "string",
						Description: "Filter by status (active, completed, archived). Empty for all.",
						Enum:        []string{"", "active", "completed", "archived"},
					},
				},
			},
		},
		{
			Name:        "feature_status",
			Description: "Get detailed status of a feature including phases and PRs as JSON",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"name"},
			},
		},
		{
			Name:        "feature_doc",
			Description: "Get feature overview documentation as markdown",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"name"},
			},
		},
		{
			Name:        "feature_init",
			Description: "Initialize a new feature for tracking",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
					"description": {
						Type:        "string",
						Description: "Feature description",
					},
					"branch": {
						Type:        "string",
						Description: "Git branch name (optional)",
					},
					"worktree_path": {
						Type:        "string",
						Description: "Path to the worktree",
					},
					"git_root": {
						Type:        "string",
						Description: "Path to the git repository root",
					},
				},
				Required: []string{"name", "worktree_path", "git_root"},
			},
		},
		{
			Name:        "phase_list",
			Description: "List all phases for a feature as JSON",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"feature_name"},
			},
		},
		{
			Name:        "phase_add",
			Description: "Add a new phase to a feature",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"name": {
						Type:        "string",
						Description: "Phase name",
					},
					"description": {
						Type:        "string",
						Description: "Phase description",
					},
				},
				Required: []string{"feature_name", "name"},
			},
		},
		{
			Name:        "phase_update",
			Description: "Update a phase status",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"phase_number": {
						Type:        "string",
						Description: "Phase number",
					},
					"status": {
						Type:        "string",
						Description: "New status",
						Enum:        []string{"pending", "in_progress", "review", "merged"},
					},
				},
				Required: []string{"feature_name", "phase_number", "status"},
			},
		},
		{
			Name:        "feature_desc",
			Description: "Update a feature's description",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
					"description": {
						Type:        "string",
						Description: "New description for the feature",
					},
				},
				Required: []string{"name", "description"},
			},
		},
		{
			Name:        "phase_desc",
			Description: "Update a phase's description",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"phase_number": {
						Type:        "string",
						Description: "Phase number",
					},
					"description": {
						Type:        "string",
						Description: "New description for the phase",
					},
				},
				Required: []string{"feature_name", "phase_number", "description"},
			},
		},
		{
			Name:        "phase_doc",
			Description: "Get phase documentation as markdown",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"phase_number": {
						Type:        "string",
						Description: "Phase number",
					},
				},
				Required: []string{"feature_name", "phase_number"},
			},
		},
		{
			Name:        "pr_link",
			Description: "Link a pull request to a phase",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"phase_number": {
						Type:        "string",
						Description: "Phase number",
					},
					"url": {
						Type:        "string",
						Description: "PR URL",
					},
					"title": {
						Type:        "string",
						Description: "PR title (optional)",
					},
				},
				Required: []string{"feature_name", "phase_number", "url"},
			},
		},
		// Note tools
		{
			Name:        "note_add",
			Description: "Add a note to a feature for capturing context, learnings, or decisions",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"content": {
						Type:        "string",
						Description: "Note content",
					},
					"category": {
						Type:        "string",
						Description: "Note category: context (default), learning, claude-md, decision",
						Enum:        []string{"context", "learning", "claude-md", "decision"},
					},
				},
				Required: []string{"feature_name", "content"},
			},
		},
		{
			Name:        "note_list",
			Description: "List all notes for a feature",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"feature_name"},
			},
		},
		{
			Name:        "feature_close",
			Description: "Mark a feature as completed",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"name"},
			},
		},
		{
			Name:        "feature_archive",
			Description: "Archive a completed feature to hide it from default listings",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"name": {
						Type:        "string",
						Description: "Feature name",
					},
				},
				Required: []string{"name"},
			},
		},
		// Linear integration tools
		{
			Name:        "linear_status",
			Description: "Check Linear integration connection status",
			InputSchema: JSONSchema{
				Type:       "object",
				Properties: map[string]Property{},
			},
		},
		{
			Name:        "linear_sync",
			Description: "Sync a feature to Linear, creating project and issues",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name to sync",
					},
				},
				Required: []string{"feature_name"},
			},
		},
		{
			Name:        "linear_link",
			Description: "Link an existing Linear project to a feature",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name",
					},
					"project_id": {
						Type:        "string",
						Description: "Linear project ID",
					},
				},
				Required: []string{"feature_name", "project_id"},
			},
		},
		{
			Name:        "linear_issues",
			Description: "List Linear issues for a feature's project",
			InputSchema: JSONSchema{
				Type: "object",
				Properties: map[string]Property{
					"feature_name": {
						Type:        "string",
						Description: "Feature name (must be linked to Linear)",
					},
				},
				Required: []string{"feature_name"},
			},
		},
	}
}
