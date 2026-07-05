---
name: cli-tui
description: Use when designing AgentBridge terminal UX, Cobra commands, Bubble Tea flows, Lip Gloss styling, provider or model pickers, workflow runner displays, status tables, prompts, or friendly errors.
---

# CLI TUI

## Core Rule

The terminal UI should make local workflow orchestration understandable without hiding important safety and provider details. Use Cobra for commands, Bubble Tea for interactive flows where useful, and Lip Gloss for terminal styling when needed.

## UX Principles

- Prefer explicit prompts for provider, model, workflow, session, and checkpoint choices.
- Show what will run before it runs.
- Make provider/model values configurable and visibly tied to the selected workflow.
- Surface local session paths and generated artifacts.
- Show progress per workflow step with status, provider, duration, and result.
- Keep errors actionable: what failed, likely reason, and next command or choice.
- Do not display secrets, raw environment variables, or unnecessarily large provider output.

## Expected Screens and Flows

- Start or resume session.
- Select workflow file.
- Select or confirm provider/model values.
- Preview workflow steps.
- Run workflow with status table.
- Review generated artifacts.
- Confirm retries, fixes, or handoffs.

## Output Expected

Produce one or more of:

- CLI flow design.
- Cobra command plan.
- Bubble Tea model/update/view plan for interactive flows.
- Lip Gloss styling guidance when styling is needed.
- Prompt text and validation behavior.
- Status table layout.
- Friendly error copy.
- Docs updates for `docs/WORKFLOW_SPEC.md` or future CLI docs.

## Common Mistakes

- Creating a flashy UI that obscures workflow state.
- Auto-running provider steps before the user can review the plan.
- Printing raw provider logs by default.
- Letting long text break table layout or bury the next action.
