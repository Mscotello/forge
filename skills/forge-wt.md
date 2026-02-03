# forge-wt Skill

Use this skill when the user wants to manage git worktrees.

## When to Use

- User wants to create a new worktree
- User wants to switch between worktrees
- User wants to clean up worktrees
- User mentions "worktree" or working on multiple branches

## Commands

### Create a worktree
```bash
forge wt add <name>              # New branch from HEAD
forge wt add <name> <branch>     # Track existing branch
forge wt add <name> --no-hooks   # Skip setup hooks
```

### List worktrees
```bash
forge wt list
```

### Remove a worktree
```bash
forge wt rm <name>
forge wt rm <name> --force  # Force if dirty
```

### Initialize config
```bash
forge wt init  # Creates .forge.yaml
```

## Configuration

The `.forge.yaml` file at git root configures worktree behavior:

```yaml
worktree:
  dir: worktrees
  copy:
    - .env
    - .secrets.env
  hooks:
    - uv venv && uv sync
```

## Example Workflow

1. User: "I need to work on the login feature"
2. Run: `forge wt add login-feature`
3. This creates worktree, copies .env files, runs setup hooks
4. Tell user: `cd worktrees/login-feature`
