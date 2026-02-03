# forge-mcp Skill

Use this skill when the user wants to use forge as an MCP server for agent integration.

## When to Use

- User wants to configure forge as an MCP server
- User asks about agent integration with feature tracking
- User mentions MCP or Model Context Protocol

## Commands

### Start MCP server
```bash
forge mcp serve
```

This starts a JSON-RPC 2.0 server on stdin/stdout implementing the MCP protocol.

## MCP Configuration

Add to your MCP client configuration (e.g., Claude Code):

```json
{
  "mcpServers": {
    "forge-feature": {
      "command": "forge",
      "args": ["mcp", "serve"]
    }
  }
}
```

## Available Tools

| Tool | Description |
|------|-------------|
| `feature_list` | List all features (optional status filter) |
| `feature_status` | Get feature details as JSON |
| `feature_doc` | Get feature overview as markdown |
| `feature_init` | Initialize a new feature |
| `phase_list` | List phases for a feature as JSON |
| `phase_add` | Add a new phase |
| `phase_update` | Update phase status |
| `phase_doc` | Get phase details as markdown |
| `pr_link` | Link a PR to a phase |
| `feature_close` | Mark feature as completed |

## Tool Schemas

### feature_list
```json
{
  "status": "active|completed|archived"  // optional filter
}
```

### feature_status / feature_doc
```json
{
  "name": "feature-name"  // required
}
```

### feature_init
```json
{
  "name": "feature-name",           // required
  "worktree_path": "/path/to/wt",   // required
  "git_root": "/path/to/repo",      // required
  "description": "optional desc"
}
```

### phase_add
```json
{
  "feature_name": "feature-name",   // required
  "name": "Phase Name",             // required
  "description": "optional desc"
}
```

### phase_update
```json
{
  "feature_name": "feature-name",   // required
  "phase_number": "1",              // required
  "status": "pending|in_progress|review|merged"  // required
}
```

### phase_doc
```json
{
  "feature_name": "feature-name",   // required
  "phase_number": "1"               // required
}
```

### pr_link
```json
{
  "feature_name": "feature-name",   // required
  "phase_number": "1",              // required
  "url": "https://github.com/...",  // required
  "title": "optional PR title"
}
```

### feature_close
```json
{
  "name": "feature-name"  // required
}
```

## Example Agent Usage

An agent can:
1. Call `feature_init` when starting a new feature
2. Call `phase_update` as work progresses
3. Call `pr_link` after creating PRs
4. Call `feature_status` or `feature_doc` to check progress
5. Call `phase_doc` to get details on a specific phase
6. Call `feature_close` when the feature is complete
