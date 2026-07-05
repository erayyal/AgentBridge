---
name: session-context
description: Use when preserving context between providers, designing session folders, summaries, handoff prompts, decisions logs, changed-file tracking, or context compaction.
---

# Session Context

## Core Rule

AgentBridge must make context portable. A provider handoff should rely on normalized local artifacts, not hidden terminal history or provider-specific session memory.

## Session Folder Layout

Use a stable local session layout such as:

```text
.agentbridge/sessions/<session-id>/
  metadata.json
  summary.md
  handoff-context.md
  decisions.md
  changed-files.txt
  git-diff.patch
  steps/
    <step-id>/
      prompt.md
      provider-result.json
      summary.md
      handoff-context.md
      changed-files.txt
      git-diff.patch
```

Exact paths may evolve, but the separation between human-readable markdown and structured JSON should remain.

## Context Rules

- Preserve the original user objective.
- Record assumptions, decisions, and unresolved questions.
- Track changed files and relevant diffs after each step.
- Summarize provider output in a neutral, provider-agnostic style.
- Compact long histories into concise summaries before handing off to another provider.
- Keep secrets, tokens, private account identifiers, and unrelated local file content out of session artifacts.

## Handoff Context

Every handoff should include:

- Current objective.
- Completed work.
- Relevant files and artifacts.
- Decisions already made.
- Constraints and do-not rules.
- Known risks or test gaps.
- Specific next action requested from the target provider.

## Output Expected

Produce one or more of:

- Session artifact layout.
- Summary or handoff template changes.
- Context compaction rules.
- Decisions log guidance.
- Docs updates for `docs/SESSION_CONTEXT.md`.

## Common Mistakes

- Copying full terminal transcripts when a compact summary is enough.
- Depending on one provider's hidden session state.
- Omitting changed files or diffs from handoff material.
- Mixing secrets or private environment details into artifacts.
