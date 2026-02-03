# forge-feature Skill

Use this skill when the user wants to track multi-phase feature development.

## When to Use

- User starts a new feature that spans multiple PRs
- User wants to track progress across phases
- User mentions "feature", "phases", or multi-PR workflows
- User asks about current feature status

## Commands

### Initialize a feature
```bash
forge feature init <name>                          # Initialize feature
forge feature init <name> --description "desc"     # With description
```

This creates:
- Database entry for tracking
- Initial phase with status "pending"

### Check status
```bash
forge feature status    # Current feature in this worktree
forge feature list      # All features across worktrees
```

### Manage phases
```bash
forge feature phase add "Phase Name"              # Add new phase
forge feature phase set 2                         # Set current phase to 2
forge feature phase status 1 in_progress          # Update phase 1 status
forge feature phase status 2 review               # Mark phase 2 as in review
```

Phase statuses: `pending`, `in_progress`, `review`, `merged`

### Link PRs
```bash
forge feature pr link 1 https://github.com/owner/repo/pull/123
```

### Close a feature
```bash
forge feature close    # Mark current feature as complete
```

## Example Workflow

1. User: "I'm starting the user-auth feature"
2. Run: `forge feature init user-auth --description "Add user authentication"`
3. Work on phase 1...
4. Run: `forge feature phase status 1 in_progress`
5. Create PR, then: `forge feature pr link 1 <pr-url>`
6. After merge: `forge feature phase status 1 merged`
7. Run: `forge feature phase add "OAuth Integration"`
8. Run: `forge feature phase set 2`
9. Repeat for remaining phases
10. Run: `forge feature close` when complete

## Writing Good Phase Descriptions

Phase descriptions should enable agents to work without additional context.
Use `forge feature phase desc <n> "<description>"` to update descriptions.

### What to Include

1. **Files to create/modify** - Include full paths
2. **Step-by-step implementation plan** - Numbered steps
3. **Code patterns or signatures** - Function names, types, interfaces
4. **Dependencies** - What must be complete from earlier phases
5. **Test/verification steps** - How to verify the phase works

### Example Structure

```markdown
### Files to modify:
- internal/auth/jwt.go - Add ValidateToken function
- cmd/server.go - Add auth middleware to router

### Implementation:
1. Create ValidateToken(token string) (*Claims, error)
2. Create AuthMiddleware using ValidateToken
3. Wire middleware into router before protected routes

### Dependencies:
- Phase 1 must be complete (user model exists)

### Test:
go test ./internal/auth/...
curl -H "Authorization: Bearer <token>" localhost:8080/api/protected
```

### Tips

- Write as if explaining to someone unfamiliar with the codebase
- Include enough detail that you could implement it with no memory
- Use markdown formatting for readability
- Reference specific function/type names where possible

## Database Location

Features are stored in `~/.config/forge/features.db` (SQLite).
This allows tracking across multiple worktrees and repositories.

All feature and phase data is stored in the database - no files are created in the repository.
