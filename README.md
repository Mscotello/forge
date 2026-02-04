# forge

A CLI toolkit for automating development workflows, with deep integration for [Claude Code](https://claude.ai/claude-code) and [Linear](https://linear.app).

## Features

- **Worktree Management** - Create and manage git worktrees with automatic file copying and setup hooks
- **Feature Tracking** - Track multi-phase feature development across worktrees with a local SQLite database
- **Linear Integration** - Sync features to Linear as projects with phases as issues
- **CI Testing** - Run GitHub Actions workflows locally
- **MCP Server** - Model Context Protocol server for Claude Code integration

## Installation

```bash
go install github.com/Mscotello/forge@latest
```

Or build from source:

```bash
git clone https://github.com/Mscotello/forge.git
cd forge
go build -o forge
```

## Commands

### `forge wt` - Worktree Management

Manage git worktrees with automatic file copying and setup hooks.

```bash
forge wt add my-feature              # Create worktree with new branch from HEAD
forge wt add my-feature feat/foo     # Track existing branch
forge wt add my-feature -b feat/foo  # Create new branch with custom name
forge wt add my-feature --no-hooks   # Skip setup hooks

forge wt list                        # List all worktrees
forge wt rm my-feature               # Remove worktree
forge wt rm my-feature --force       # Force remove

forge wt init                        # Generate .forge.yaml template
```

### `forge feature` - Feature Tracking

Track multi-phase feature development with phases, PRs, and notes.

```bash
# Feature lifecycle
forge feature init <name>            # Start tracking a feature
forge feature status                 # View current feature status
forge feature list                   # List all features
forge feature desc "Description"     # Update feature description
forge feature close                  # Mark complete
forge feature archive                # Hide from default list

# Phase management
forge feature phase add <name>       # Add a new phase
forge feature phase status <n> <s>   # Update: pending|in_progress|review|merged
forge feature phase desc <n> <text>  # Update phase description
forge feature phase show <n>         # View phase details

# PR tracking
forge feature pr link <phase> <url>  # Link PR to phase

# Notes (capture context, learnings, decisions)
forge feature note add "Content"     # Add a note
forge feature note add -c learning "Content"  # With category
forge feature note list              # List notes
forge feature note show <id>         # View note
forge feature note rm <id>           # Delete note
```

**Note categories:** `context`, `learning`, `decision`, `claude-md`

### `forge linear` - Linear Integration

Sync features to Linear for team collaboration.

```bash
forge linear auth                    # Set up authentication
forge linear status                  # Check connection status
forge linear teams                   # List available teams

forge linear sync                    # Sync current feature
forge linear sync --name <feature>   # Sync specific feature
forge linear sync --all              # Sync all active features

forge linear link <project-id>       # Link existing Linear project
forge linear unlink                  # Remove Linear association
forge linear open                    # Open in browser

forge linear enable                  # Enable integration
forge linear disable                 # Disable integration
```

**What syncs:**
- Feature → Linear Project (with you as lead/member)
- Phase → Linear Issue (assigned to you)
- Phase status → Workflow state (pending→unstarted, in_progress→started, merged→completed)
- Notes → Project updates

### `forge ci` - Local CI Testing

Run GitHub Actions workflows locally.

```bash
forge ci run                         # Run default workflow
forge ci run --workflow <name>       # Run specific workflow
forge ci run --job <name>            # Run specific job
forge ci list                        # List available workflows
```

### `forge claude` - Claude Code Setup

Set up Claude Code integration with a global CLAUDE.md.

```bash
forge claude init                    # Create CLAUDE.md in current repo
forge claude init --global           # Install to global Claude settings
```

### `forge mcp` - MCP Server

Start the Model Context Protocol server for Claude Code integration.

```bash
forge mcp serve                      # Start MCP server on stdin/stdout
```

## Configuration

### Repository Config (`.forge.yaml`)

Create in your git repository root:

```yaml
worktree:
  dir: worktrees          # Where to create worktrees (relative to git root)

  copy:                   # Files to copy from main worktree
    - .env
    - .env.local

  hooks:                  # Commands to run after creating worktree
    - npm install
    - uv venv && uv sync
```

Run `forge wt init` to generate a template.

### Global Config

Located at `~/.config/forge/config.yaml` (Linux) or `~/Library/Application Support/forge/config.yaml` (macOS):

```yaml
linear:
  enabled: true
  api_key: lin_api_...    # Or use FORGE_LINEAR_API_KEY env var
  team_id: <team-uuid>
```

## Claude Code Integration

### MCP Setup

Add to your Claude Code MCP configuration:

```json
{
  "mcpServers": {
    "forge": {
      "command": "forge",
      "args": ["mcp", "serve"]
    }
  }
}
```

### Available MCP Tools

| Tool | Description |
|------|-------------|
| `forge_help` | Full documentation and usage guide |
| `feature_init` | Initialize a new feature |
| `feature_status` | Get current feature status |
| `feature_list` | List all features |
| `feature_close` | Close a feature |
| `feature_archive` | Archive a completed feature |
| `feature_doc` | Get feature overview as markdown |
| `phase_add` | Add a new phase |
| `phase_update` | Update phase status |
| `phase_list` | List phases for a feature |
| `phase_doc` | Get phase documentation |
| `pr_link` | Link PR to phase |
| `note_add` | Add a note to capture context/learnings |
| `note_list` | List notes for a feature |
| `linear_status` | Check Linear connection |
| `linear_sync` | Sync feature to Linear |
| `linear_link` | Link existing Linear project |
| `linear_issues` | List Linear issues for feature |

### Global CLAUDE.md

Install forge instructions globally so Claude Code knows how to use it:

```bash
forge claude init --global
```

This adds feature tracking documentation to `~/.claude/CLAUDE.md`.

## Linear Integration Details

### Authentication

1. Create a Personal API Key at [Linear Settings > API](https://linear.app/settings/api)
2. Run `forge linear auth` and paste your key
3. Select your team

Or set the environment variable:
```bash
export FORGE_LINEAR_API_KEY=lin_api_...
```

### Sync Behavior

- **New features** create a new Linear project
- **Existing features** update the linked project
- **Phases** sync as issues with workflow states mapped:
  - `pending` → Unstarted
  - `in_progress` / `review` → Started
  - `merged` → Completed
- **Notes** sync as project updates (status notes)

## Data Storage

| Data | Location |
|------|----------|
| Features DB | `~/.config/forge/features.db` (SQLite) |
| Config | `~/.config/forge/config.yaml` |
| Repo config | `.forge.yaml` in git root |

## Development

```bash
# Build
go build -o forge

# Test
go test ./...

# Lint
golangci-lint run

# Install globally
go install
```

## License

MIT
