---
name: ci-status
description: Check CI pipeline status on GitHub Actions and GitLab CI.
user-invocable: true
allowed-tools: Bash(gh run *), Bash(glab ci *), Bash(git branch --show-current)
argument-hint: [branch]
---

# Check CI Status

Check CI pipeline status for branch: $ARGUMENTS (default: current branch).

## Steps

1. Determine the branch (use `$0` if provided, otherwise current git branch)
2. Check **GitHub Actions**: `gh run list --branch <branch> --limit 5`
3. Check **GitLab CI** (code is mirrored to gitlab.ddbuild.io): `glab ci list --repo DataDog/auto_inject`
4. For the current branch, show detailed job status: `glab ci status --repo DataDog/auto_inject --branch <branch>`
5. For any failures, show failed job logs: `gh run view <run-id> --log-failed`
6. Summarize: passed, failed, or in-progress, with actionable next steps
