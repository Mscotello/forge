# Forge Architecture

This directory contains architecture documentation for forge.

## Documents

- [Feature Tracking System](./feature-tracking.md) - Multi-phase feature tracking
- [MCP Server](./mcp-server.md) - Model Context Protocol server

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              User / Agent                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────────────┐              ┌─────────────────────┐              │
│   │   CLI Interface     │              │    MCP Server       │              │
│   │   (forge ...)       │              │  (forge mcp serve)  │              │
│   └──────────┬──────────┘              └──────────┬──────────┘              │
│              │                                    │                         │
│              └────────────────┬───────────────────┘                         │
│                               │                                             │
│                    ┌──────────▼──────────┐                                  │
│                    │   internal/*        │                                  │
│                    │  (Business Logic)   │                                  │
│                    └──────────┬──────────┘                                  │
│                               │                                             │
│              ┌────────────────┴────────────────┐                            │
│              │                                 │                            │
│    ┌─────────▼─────────┐             ┌────────▼────────┐                   │
│    │   Config Files    │             │    SQLite DB    │                   │
│    │   .forge.yaml     │             │  ~/.config/...  │                   │
│    └───────────────────┘             └─────────────────┘                   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Package Structure

```
forge/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── wt.go              # Worktree commands
│   ├── feature.go         # Feature tracking commands
│   ├── mcp.go             # MCP server command
│   └── ci.go              # CI commands
├── internal/
│   ├── config/            # Configuration loading
│   ├── git/               # Git operations
│   ├── feature/           # Feature tracking
│   │   ├── types.go       # Data types
│   │   ├── db.go          # Database layer
│   │   ├── feature.go     # Feature operations
│   │   ├── phase.go       # Phase operations
│   │   ├── pr.go          # PR operations
│   │   └── docs.go        # Documentation generation
│   ├── mcp/               # MCP server
│   │   ├── types.go       # Protocol types
│   │   ├── server.go      # Server implementation
│   │   ├── tools.go       # Tool definitions
│   │   └── handlers.go    # Tool handlers
│   ├── ci/                # CI operations
│   └── fileutil/          # File utilities
├── skills/                # Claude Code skills
└── docs/
    ├── architecture/      # This directory
    └── features/          # Feature documentation (generated)
```

## Design Principles

1. **Thin commands**: CLI commands delegate to internal packages
2. **Error wrapping**: Use `fmt.Errorf("context: %w", err)`
3. **Output conventions**: stderr for progress, stdout for data
4. **Defaults**: Return sensible defaults for missing config
5. **Pure Go**: No CGO dependencies (modernc.org/sqlite)
