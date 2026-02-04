# forge - Personal CLI Toolkit

## Overview

`forge` is a Go-based CLI toolkit for automating common development tasks.
Built with Cobra for extensibility.

## Commands

### Worktree Management (`forge wt`)
- `forge wt add <name> [branch]` - Create worktree with file copying and hooks
- `forge wt rm <name>` - Remove a worktree
- `forge wt list` - List all worktrees
- `forge wt init` - Create .forge.yaml config template

### Feature Tracking (`forge feature`)
- `forge feature init <name>` - Initialize a new feature (auto-detects git branch)
- `forge feature status` - Show current feature/phase status
- `forge feature list` - List all features across worktrees
- `forge feature close` - Mark feature as complete
- `forge feature branch [name]` - Show or set the feature branch
- `forge feature phase add <name>` - Add new phase
- `forge feature phase set <n>` - Set current phase
- `forge feature phase status <n> <status>` - Update phase status (pending/in_progress/review/merged)
- `forge feature phase desc <n> <description>` - Update phase description
- `forge feature phase show <n>` - Show phase details including description
- `forge feature pr link <phase> <url>` - Link PR to phase

#### Writing Phase Descriptions
Phase descriptions should be self-contained implementation plans that allow an agent to work without additional context. Include:
- Files to create/modify
- Step-by-step implementation plan
- Code patterns or snippets
- Test/verification steps

### Linear Integration (`forge linear`)
- `forge linear auth` - Configure API key and team
- `forge linear status` - Check connection status
- `forge linear teams` - List available teams
- `forge linear sync` - Sync current feature to Linear
- `forge linear sync --name <feature>` - Sync specific feature
- `forge linear sync --all` - Sync all active features
- `forge linear link <project-id>` - Link existing Linear project
- `forge linear unlink` - Remove Linear association
- `forge linear open` - Open project in browser
- `forge linear enable/disable` - Toggle integration

### Claude Integration (`forge claude`)
- `forge claude init` - Add forge instructions to ./CLAUDE.md
- `forge claude init --global` - Add to ~/.claude/CLAUDE.md

### MCP Server (`forge mcp`)
- `forge mcp serve` - Start MCP server on stdin/stdout
- `forge mcp usage` - Show detailed MCP tool documentation
- `forge mcp build` - Build the Docker image
- `forge mcp start` - Start MCP server in Docker container
- `forge mcp stop` - Stop the MCP server container
- `forge mcp restart` - Rebuild and restart the container
- `forge mcp logs` - Show container logs

## Development

### Build
```bash
go build -o forge
```

### Test
```bash
go test ./...
```

### Install globally
```bash
go install
```

### Lint
```bash
golangci-lint run
```

## Adding New Commands

1. Create a new file in `cmd/` (e.g., `cmd/mycommand.go`)
2. Define the command using Cobra patterns (see existing commands)
3. Register in `cmd/root.go` via `rootCmd.AddCommand()`
4. Create a matching skill in `skills/forge-mycommand.md`
5. Update this CLAUDE.md with command documentation

## Go CLI Best Practices

### Project Structure
- `cmd/` - Command definitions (one file per command group)
- `internal/` - Private packages (not importable by other modules)
- `pkg/` - Public packages (if sharing code, not used here)

### Cobra Patterns
- Use `RunE` instead of `Run` to return errors properly
- Keep command definitions thin, delegate to internal packages
- Use persistent flags for options shared across subcommands
- Add examples to each command's `Example` field

### Error Handling
- Return errors, don't `os.Exit()` directly (except in main)
- Use `fmt.Errorf("context: %w", err)` for error wrapping
- Provide actionable error messages

### Configuration
- Use Viper for config file support (integrates with Cobra)
- Support XDG paths: `~/.config/forge/config.yaml`
- Allow env var overrides with `FORGE_` prefix

### Output
- Use stderr for errors and progress
- Use stdout for command output (pipeable)
- Support `--quiet` and `--verbose` flags
- Consider `--json` output for scripting

### Testing
- Table-driven tests for command parsing
- Use `bytes.Buffer` to capture command output
- Test both success and error paths

## Skills

When adding a new command, create a corresponding skill in `skills/`.
Skills help Claude Code use forge commands effectively.

See `skills/forge-wt.md` for the pattern.

## Maintaining Claude Instructions

The file `cmd/claude_instructions.md` is embedded into the binary and installed via `forge claude init`.

**When to update:**
- Adding new commands or MCP tools
- Changing workflows or best practices
- Fixing common user issues
- Adding new integrations (e.g., Linear features)

**How to update:**
1. Edit `cmd/claude_instructions.md`
2. Rebuild: `go build -o forge && go install`
3. Test: `forge claude init --global` (will say "already present" if unchanged)
4. Users get updates by running `forge claude init` again

**What to include:**
- Quick reference for all commands
- Workflow guidance (starting, working, completing features)
- MCP tool list for Claude Code users
- Common issues and solutions
- Best practices

Keep it concise - this goes into CLAUDE.md files that Claude reads on every session.
