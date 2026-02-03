# forge-ci Skill

Use this skill when the user wants to run CI checks locally before pushing.

## When to Use

- User wants to run tests/lint before pushing
- User wants to check if CI will pass
- User mentions "CI", "GitHub Actions", or "workflow"
- User asks to run checks locally

## Commands

### Run default checks (lint + tests)
```bash
forge ci                        # Quick checks + unit tests
forge ci --integration          # Include integration tests
forge ci --all                  # Run everything including builds
forge ci --dry-run              # Show what would run
```

### Run specific workflow
```bash
forge ci -w pr                  # Run jobs from pr.yml
forge ci -w ci                  # Run jobs from ci.yml
```

### List available jobs
```bash
forge ci list                   # Show all jobs
forge ci list --all             # Include build jobs
```

### Run a specific job
```bash
forge ci run lint               # Run just the lint job
forge ci run test               # Run just the test job
forge ci run pr:lint            # Job from specific workflow
forge ci run lint --dry-run     # Preview what would run
```

### Initialize config
```bash
forge ci init                   # Creates .forge-ci.yaml
```

## Job Categories

Jobs are automatically categorized based on their names:

- **quick**: lint, format, typecheck, style checks (run by default)
- **test**: unit tests (run by default)
- **integration**: integration/e2e tests (requires `--integration`)
- **build**: docker, deploy, publish, release (requires `--all`)

## Configuration

The optional `.forge-ci.yaml` file customizes local CI:

```yaml
ci:
  workflow: pr                    # Default workflow to run
  default_jobs: [lint, test]      # Override default jobs
  skip_jobs: [build-docker]       # Always skip these jobs
  env:
    PYTHON_VERSION: "3.12"        # Environment overrides
```

## What Gets Run

Steps with `run:` commands are executed locally. Steps with `uses:`
(marketplace actions) are skipped since they require GitHub's infrastructure.

GitHub Actions expressions are translated:
- `${{ env.VAR }}` → `$VAR`
- `${{ secrets.X }}` → (skipped)
- `${{ github.workspace }}` → `.`

## Example Workflow

1. User: "Run CI checks before I push"
2. Run: `forge ci`
3. This executes lint and test jobs from .github/workflows/
4. If checks pass, user can push with confidence

## Tips

- Use `--dry-run` first to see what commands will run
- Use `forge ci list` to discover available jobs
- Jobs run in dependency order (respects `needs:`)
- Failed jobs stop execution and show which step failed
