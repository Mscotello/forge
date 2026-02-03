# forge

Personal CLI toolkit for automating common development tasks.

## Installation

```bash
go install github.com/scotello/forge@latest
```

Or build from source:

```bash
git clone https://github.com/scotello/forge.git
cd forge
go build -o forge
```

## Commands

### `forge wt` - Worktree Management

Manage git worktrees with automatic file copying and setup hooks.

```bash
# Create a new worktree
forge wt add my-feature              # New branch from HEAD
forge wt add my-feature feat/foo     # Track existing branch
forge wt add my-feature -b feat/foo  # Create new branch with custom name
forge wt add my-feature --no-hooks   # Skip setup hooks

# List worktrees
forge wt list

# Remove a worktree
forge wt rm my-feature
forge wt rm my-feature --force

# Initialize config
forge wt init
```

## Configuration

Create a `.forge.yaml` file in your git repository root:

```yaml
worktree:
  dir: worktrees  # Where to create worktrees

  copy:
    # Files to copy from main worktree
    - .env
    - .secrets.env

  hooks:
    # Commands to run after creating worktree
    - uv venv && uv sync
    - npm install
```

Run `forge wt init` to generate a template config.

## License

MIT
