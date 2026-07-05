---
name: git-safety
description: Use when working on git checkpoints, branches, worktrees, diff capture, revert guidance, destructive command protection, or review-before-apply workflows.
---

# Git Safety

## Core Rule

AgentBridge should help users make safe local progress. It may inspect and capture git state, but it must not auto-run destructive commands.

## Safety Checks

- Detect whether the workspace is a git repository.
- Detect dirty state before provider steps.
- Offer a checkpoint before running implementation or fix steps.
- Capture changed files and diffs after each step.
- Keep user changes separate from provider-generated changes when possible.
- Prefer branches or worktrees for risky workflows.
- Require explicit confirmation before destructive commands.

## Destructive Commands

Never auto-run commands such as:

- `git reset --hard`
- `git clean -fd`
- `git checkout -- <path>`
- branch deletion
- force push
- removing untracked files

If a revert is needed, present options and consequences first.

## Artifacts

Capture these when applicable:

- `changed-files.txt`
- `git-diff.patch`
- checkpoint commit hash or branch name
- pre-step and post-step status summaries

## Output Expected

Produce one or more of:

- Git safety plan.
- Checkpoint strategy.
- Diff capture behavior.
- Revert guidance.
- Review-before-apply workflow.
- Docs updates for `docs/ARCHITECTURE.md`, `docs/WORKFLOW_SPEC.md`, or `docs/SECURITY.md`.

## Common Mistakes

- Assuming every workspace is a git repository.
- Overwriting uncommitted user work.
- Treating generated patches as safe without review.
- Reverting files that AgentBridge did not change.
