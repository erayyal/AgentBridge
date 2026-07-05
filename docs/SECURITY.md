# Security

## Purpose

This document captures security and privacy assumptions for AgentBridge as a local-first developer tool.

## Current Assumptions

- AgentBridge runs on the user's machine.
- Provider CLIs handle their own authentication.
- The main flow should not collect API keys.
- Session artifacts may contain sensitive project context and must be treated as local developer data.
- Provider command templates live in `.agentbridge/config.json` and should not contain secrets.
- Provider command templates are argv arrays executed with `exec.Command`, not shell strings.

## MVP Scope

- Never store provider secrets.
- Redact environment variables and obvious secret patterns from logs.
- Keep session artifacts local by default.
- Avoid background cloud services.
- Require review before destructive git operations.
- Document what is captured in session files.
- Capture git status and diff without committing, resetting, or discarding changes.
- Store raw provider output locally for diagnostics when provider commands run.
- `dry-run` must not call provider CLIs or create session artifacts.
- `smoke-test` must warn before calling a real provider CLI unless `--yes` is passed.
- `smoke-test` uses a read-only prompt by default and still captures artifacts locally.

## Provider Command Safety

Default templates:

```json
{
  "codex": ["exec", "--sandbox", "workspace-write", "{{prompt}}"],
  "claude": ["-p", "{{prompt}}"],
  "gemini": ["-p", "{{prompt}}"]
}
```

These templates do not require API keys. They rely on the user's existing local CLI subscription login. If edited, keep secrets out of `.agentbridge/config.json`; use provider CLI login mechanisms instead.

## Non-Goals

- Enterprise secret management.
- Hosted execution.
- Multi-user access control.
- Compliance certifications.
- Automatic upload of logs or telemetry.

## Open Questions

- What redaction patterns should be included first?
- Should session folders be excluded from git by default?
- How should users purge session history?
- What warning should be shown before capturing diffs from private repositories?
