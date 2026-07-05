# Session Context

## Purpose

Session context lets AgentBridge preserve task state between different provider CLIs using normalized local markdown and JSON artifacts.

## Current Assumptions

- Provider hidden session state is not portable.
- Markdown is best for human-readable handoff context.
- JSON is best for structured provider results and metadata.
- Long provider output should be compacted before handoff.
- Session storage is filesystem-first for the MVP.

## MVP Scope

- Session metadata in `session.json`.
- Per-step summaries.
- Per-step handoff context.
- Decisions log.
- Changed files list.
- Git diff patch when applicable.
- Per-step provider result records.
- Raw provider output for diagnostic review.

## Folder Format

```text
.agentbridge/sessions/<timestamp>-<slug>/
  session.json
  decisions.md
  steps/
    001-<step-id>/
      summary.md
      handoff-context.md
      provider-result.json
      raw-output.txt
      changed-files.txt
      git-diff.patch
```

## Non-Goals

- Storing secrets or full environment snapshots.
- Reliance on one provider's proprietary session format.
- Unlimited transcript capture by default.
- Cloud synchronization of sessions.

## Open Questions

- Which artifacts should be required vs optional?
- How should context compaction preserve important code references?
- Should old sessions be archived, compressed, or left as plain files?
