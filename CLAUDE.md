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
