# Feature Tracking System

## Overview

The feature tracking system enables tracking multi-phase feature development across worktrees. It maintains a global SQLite database as the single source of truth - no files are created in repositories.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         forge feature commands                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│              ┌────────────────────────────────────────────┐                 │
│              │           internal/feature                 │                 │
│              │                                            │                 │
│              │  ┌─────────┐ ┌─────────┐ ┌─────────┐      │                 │
│              │  │ feature │ │  phase  │ │   pr    │      │                 │
│              │  │  .go    │ │  .go    │ │  .go    │      │                 │
│              │  └────┬────┘ └────┬────┘ └────┬────┘      │                 │
│              │       │          │           │            │                 │
│              │       └──────────┼───────────┘            │                 │
│              │                  │                        │                 │
│              │         ┌────────▼────────┐               │                 │
│              │         │     db.go       │               │                 │
│              │         │   (SQLite)      │               │                 │
│              │         └────────┬────────┘               │                 │
│              │                  │                        │                 │
│              │         ┌────────▼────────┐               │                 │
│              │         │    docs.go      │               │                 │
│              │         │ (MD generation) │               │                 │
│              │         └─────────────────┘               │                 │
│              └────────────────────────────────────────────┘                 │
│                                                                             │
│                       ┌───────────────────┐                                │
│                       │ ~/.config/forge/  │                                │
│                       │   features.db     │                                │
│                       │   (SQLite)        │                                │
│                       └───────────────────┘                                │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Data Model

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│    features     │       │     phases      │       │       prs       │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ id (PK)         │──┐    │ id (PK)         │──┐    │ id (PK)         │
│ name            │  │    │ feature_id (FK) │◄─┘    │ phase_id (FK)   │◄─┘
│ description     │  │    │ phase_number    │       │ url             │
│ worktree_path   │  │    │ name            │       │ title           │
│ git_root        │  │    │ description     │       │ status          │
│ status          │  └───►│ status          │       │ pr_number       │
│ current_phase   │       │ created_at      │       │ created_at      │
│ created_at      │       │ updated_at      │       └─────────────────┘
│ updated_at      │       └─────────────────┘
│ closed_at       │
└─────────────────┘
```

### Status Values

| Entity | Status | Description |
|--------|--------|-------------|
| Feature | `active` | Currently being worked on |
| Feature | `completed` | All phases done |
| Feature | `archived` | Closed without completion |
| Phase | `pending` | Not started |
| Phase | `in_progress` | Being worked on |
| Phase | `review` | PR open for review |
| Phase | `merged` | PR merged |
| PR | `open` | PR is open |
| PR | `merged` | PR merged |
| PR | `closed` | PR closed without merge |

## CLI Commands

| Command | Description |
|---------|-------------|
| `forge feature init <name>` | Initialize feature in database |
| `forge feature status` | Show current feature/phase status |
| `forge feature list` | List all features |
| `forge feature phase add <name>` | Add new phase |
| `forge feature phase set <n>` | Set current phase |
| `forge feature phase status <n> <status>` | Update phase status |
| `forge feature pr link <phase> <url>` | Link PR to phase |
| `forge feature close` | Mark feature complete |

## Database Location

The SQLite database is stored at `~/.config/forge/features.db`. This location:
- Is global across repositories
- Allows tracking worktrees in different repos
- Persists even if worktrees are deleted
- Avoids git conflicts during development

## Documentation Generation

Documentation is generated on-demand from database content via MCP tools:
- `feature_doc` - Returns feature overview as markdown
- `phase_doc` - Returns phase details as markdown

This approach:
- Uses SQLite as the single source of truth
- No file conflicts in git
- Documentation always reflects current state
- Agents can retrieve docs via MCP

## Usage Flow

1. **Initialize**: `forge feature init user-auth`
   - Creates database entry
   - Creates initial phase

2. **Work on phase**: Make changes
   - `forge feature phase status 1 in_progress`

3. **Create PR**: Open pull request
   - `forge feature pr link 1 <url>`
   - `forge feature phase status 1 review`

4. **Merge**: After PR merges
   - `forge feature phase status 1 merged`

5. **Next phase**: Add and start next phase
   - `forge feature phase add "API Integration"`
   - `forge feature phase set 2`

6. **Complete**: When all phases done
   - `forge feature close`
