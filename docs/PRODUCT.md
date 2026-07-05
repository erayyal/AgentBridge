# Product

## Purpose

AgentBridge is a local multi-provider AI agent workflow orchestrator. It helps developers hand off the same coding task between Claude Code, OpenAI Codex, and Gemini CLI while preserving session context through normalized local artifacts.

## Current Assumptions

- Users already have one or more provider CLIs installed.
- The default auth path is existing subscription CLI login.
- Provider/model names in examples are configurable placeholders.
- The MVP is a Go CLI that runs locally and stores session/history data on the user's machine.
- Filesystem-based JSON and Markdown storage is preferred for MVP.
- Provider CLIs may expose inconsistent output and limited usage information.

## MVP Scope

- Define workflow files for sequential multi-provider handoff.
- Preserve session context in markdown and JSON artifacts.
- Invoke provider CLIs through configurable provider adapters.
- Track local execution metadata and estimates without claiming official quota knowledge.
- Provide a terminal-first experience suitable for developers.

## Non-Goals

- Cloud SaaS orchestration.
- Required API keys for the main flow.
- Official provider quota or billing dashboards.
- Browser-based team collaboration.
- Replacing Claude Code, OpenAI Codex, or Gemini CLI.

## Open Questions

- Which provider CLI commands are stable enough for non-interactive execution?
- Which provider command templates should become the documented defaults after real-world CLI testing?
- When, if ever, should SQLite replace or supplement filesystem session storage?
- What public license should the repository use?
