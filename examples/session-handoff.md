# Session Handoff Example

## Original Objective

Add a `workflow.yml` runner that can execute a research step, implementation step, review step, and fix step across configured providers.

## Current State

- Research step completed by `claude/sonnet`.
- Implementation step completed by `codex/gpt-5.5` as an example configured model.
- Review step is ready for `gemini`.
- Session artifacts are stored locally under `.agentbridge/sessions/example-session/`.

## Completed Work

- Drafted workflow parsing assumptions.
- Added adapter boundary notes.
- Captured changed files in `changed-files.txt`.
- Captured patch in `git-diff.patch`.

## Decisions

- Provider auth remains subscription CLI login by default.
- API-key support is out of MVP scope.
- Workflow steps are sequential for MVP.

## Next Provider Request

Review the implementation for correctness, missing tests, unsafe git behavior, and unsupported provider assumptions. Return findings with file paths and line references when available.

## Relevant Artifacts

- `summary.md`
- `handoff-context.md`
- `provider-result.json`
- `changed-files.txt`
- `git-diff.patch`

## Constraints

- Do not require provider API keys.
- Do not claim exact remaining subscription quota.
- Do not run destructive git commands.
- Keep provider-specific behavior behind adapters.
