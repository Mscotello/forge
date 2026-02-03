# MCP Server

## Overview

Forge includes an MCP (Model Context Protocol) server that enables AI agents to interact with the feature tracking system programmatically.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              AI Agent / Client                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                    │                                        │
│                              JSON-RPC 2.0                                   │
│                              (stdin/stdout)                                 │
│                                    │                                        │
│              ┌─────────────────────▼─────────────────────┐                  │
│              │              internal/mcp                 │                  │
│              │                                           │                  │
│              │  ┌─────────────────────────────────────┐  │                  │
│              │  │           server.go                 │  │                  │
│              │  │   - Request parsing                 │  │                  │
│              │  │   - Method dispatch                 │  │                  │
│              │  │   - Response encoding               │  │                  │
│              │  └──────────────────┬──────────────────┘  │                  │
│              │                     │                     │                  │
│              │  ┌──────────────────▼──────────────────┐  │                  │
│              │  │           handlers.go               │  │                  │
│              │  │   - feature_list / feature_status   │  │                  │
│              │  │   - feature_doc / feature_init      │  │                  │
│              │  │   - phase_list / phase_add          │  │                  │
│              │  │   - phase_update / phase_doc        │  │                  │
│              │  │   - pr_link / feature_close         │  │                  │
│              │  └──────────────────┬──────────────────┘  │                  │
│              │                     │                     │                  │
│              └─────────────────────┼─────────────────────┘                  │
│                                    │                                        │
│              ┌─────────────────────▼─────────────────────┐                  │
│              │            internal/feature               │                  │
│              │           (Business Logic)                │                  │
│              └─────────────────────┬─────────────────────┘                  │
│                                    │                                        │
│              ┌─────────────────────▼─────────────────────┐                  │
│              │              SQLite DB                    │                  │
│              │         ~/.config/forge/features.db      │                  │
│              └───────────────────────────────────────────┘                  │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Protocol

The server implements MCP (Model Context Protocol) version 2024-11-05 over JSON-RPC 2.0.

### Request/Response Format

```json
// Request
{"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}}

// Response
{"jsonrpc": "2.0", "id": 1, "result": {"tools": [...]}}
```

### Methods

| Method | Description |
|--------|-------------|
| `initialize` | Handshake, returns server capabilities |
| `initialized` | Client notification (no response) |
| `tools/list` | List available tools |
| `tools/call` | Execute a tool |

## Tools

### feature_list

List all tracked features.

**Input:**
```json
{
  "status": "active"  // optional: active, completed, archived
}
```

**Output:** Array of feature objects (JSON)

### feature_status

Get detailed feature status with phases and PRs.

**Input:**
```json
{
  "name": "user-auth"  // required
}
```

**Output:** Feature object with nested phases and PRs (JSON)

### feature_doc

Get feature overview as markdown documentation.

**Input:**
```json
{
  "name": "user-auth"  // required
}
```

**Output:** Markdown formatted feature overview

### feature_init

Initialize a new feature.

**Input:**
```json
{
  "name": "user-auth",
  "worktree_path": "/path/to/worktree",
  "git_root": "/path/to/repo",
  "description": "Optional description"
}
```

**Output:** Created feature object (JSON)

### phase_list

List phases for a feature.

**Input:**
```json
{
  "feature_name": "user-auth"
}
```

**Output:** Array of phase objects (JSON)

### phase_add

Add a new phase.

**Input:**
```json
{
  "feature_name": "user-auth",
  "name": "Database Schema",
  "description": "Optional description"
}
```

**Output:** Created phase object (JSON)

### phase_update

Update phase status.

**Input:**
```json
{
  "feature_name": "user-auth",
  "phase_number": "1",
  "status": "in_progress"  // pending, in_progress, review, merged
}
```

**Output:** Success message

### phase_doc

Get phase documentation as markdown.

**Input:**
```json
{
  "feature_name": "user-auth",
  "phase_number": "1"
}
```

**Output:** Markdown formatted phase documentation

### pr_link

Link a PR to a phase.

**Input:**
```json
{
  "feature_name": "user-auth",
  "phase_number": "1",
  "url": "https://github.com/owner/repo/pull/123",
  "title": "Optional PR title"
}
```

**Output:** Created PR object (JSON)

### feature_close

Mark a feature as completed.

**Input:**
```json
{
  "name": "user-auth"
}
```

**Output:** Success message

## Client Configuration

### Claude Code

Add to `~/.claude/settings.json`:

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

### Generic Client

Start the server:
```bash
forge mcp serve
```

Send JSON-RPC requests on stdin, receive responses on stdout.

## Error Handling

Errors are returned as JSON-RPC error objects:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32602,
    "message": "Invalid params",
    "data": "name is required"
  }
}
```

Standard error codes:
- `-32700`: Parse error
- `-32600`: Invalid request
- `-32601`: Method not found
- `-32602`: Invalid params
- `-32603`: Internal error

## Testing

Send test requests manually:

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | forge mcp serve
```
