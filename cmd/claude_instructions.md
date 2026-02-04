# Forge Feature Tracking

Use `forge` to track multi-phase feature development across git worktrees, with optional Linear integration for team collaboration.

## Quick Reference

```bash
# Feature lifecycle
forge feature init <name>           # Start tracking a feature
forge feature status                # View current feature status
forge feature list                  # List all features
forge feature close                 # Mark complete
forge feature archive               # Hide from default list

# Phase management
forge feature phase add <name>      # Add a new phase
forge feature phase status <n> <s>  # Update status: pending|in_progress|review|merged
forge feature phase desc <n> <desc> # Update phase description
forge feature phase show <n>        # View phase details

# PR tracking
forge feature pr link <phase> <url> # Link PR to phase

# Notes (context, learnings, decisions)
forge feature note add "Note content"          # Add note
forge feature note add -c learning "Content"   # With category
forge feature note list                        # List all notes
forge feature note show <id>                   # View specific note
forge feature note rm <id>                     # Delete note

# Linear sync (if configured)
forge linear sync                   # Sync current feature to Linear
forge linear sync --name <feature>  # Sync specific feature
```

## Workflow

### Starting a Feature

1. Create/switch to your worktree
2. Initialize tracking: `forge feature init my-feature`
3. Add phases with detailed descriptions

### Phase Descriptions

Write descriptions that enable implementation without additional context:

```markdown
### Files to modify:
- path/to/file.go - Description of changes

### Implementation:
1. Step one
2. Step two

### Test:
go test ./...
```

### Working Through Phases

1. Update status when starting: `forge feature phase status 1 in_progress`
2. Create PR and link it: `forge feature pr link 1 https://github.com/...`
3. After merge: `forge feature phase status 1 merged`
4. Move to next phase

### Capturing Notes

Notes capture context, learnings, and decisions during development. They sync to Linear as project updates.

**Categories:**
- `context` (default) - Implementation context, environment details
- `learning` - Insights discovered during development
- `decision` - Architectural or design decisions made
- `claude-md` - Information useful for CLAUDE.md files

```bash
forge feature note add "Discovered the API uses cursor-based pagination"
forge feature note add -c decision "Using JWT instead of sessions for auth"
forge feature note add -c learning "GraphQL mutations need String! for IDs, not ID!"
```

### Completing a Feature

1. Ensure all phases are merged
2. Close: `forge feature close`
3. Optionally archive: `forge feature archive`

## MCP Tools

When using Claude Code, forge provides MCP tools:

- `feature_init`, `feature_status`, `feature_list`, `feature_close`, `feature_archive`
- `phase_add`, `phase_update`, `phase_desc`, `phase_list`, `phase_doc`
- `pr_link`
- `note_add`, `note_list` - Capture context and learnings
- `linear_sync`, `linear_status`, `linear_link`, `linear_issues`
- `forge_help` - Full documentation

## Linear Integration

If configured (`forge linear auth`), features sync to Linear:
- Feature → Linear Project (with you as lead)
- Phase → Linear Issue (assigned to you)
- Phase status → Workflow state

## Common Issues

### "No active feature in current directory"
You're not in a worktree with an initialized feature. Either:
- `cd` to the correct worktree
- Use `--name` flag: `forge linear sync --name my-feature`

### Feature stuck in wrong state
Use direct status updates:
```bash
forge feature phase status <n> merged  # Force phase to merged
forge feature close                     # Force feature closed
```

### Linear sync fails
1. Check connection: `forge linear status`
2. Re-authenticate: `forge linear auth`
3. Verify team access: `forge linear teams`

### Multiple features in same worktree
Only one feature per worktree. Use `forge feature list` to see all features and their worktree paths.

## Best Practices

1. **One feature per worktree** - Keeps context isolated
2. **Detailed phase descriptions** - Enable async work across sessions
3. **Link PRs immediately** - Maintains traceability
4. **Update status promptly** - Keeps Linear in sync
5. **Capture notes** - Document learnings and decisions for future reference
6. **Close completed features** - Prevents clutter

## Data Storage

- **SQLite**: `~/Library/Application Support/forge/features.db` (macOS)
- **Config**: `~/Library/Application Support/forge/config.yaml`
- **Linear IDs** stored in SQLite for sync tracking
