# Roadmap

## Purpose

This roadmap keeps AgentBridge development focused on a local, CLI-first MVP before optional provider SDKs or hosted features are considered.

## Current Assumptions

- The public repository should launch with clear docs and a small working Go CLI.
- The MVP should prove reliable handoff through local artifacts and configurable provider command templates.
- Provider support starts with capability discovery and safe command execution.
- API-key mode is optional and later.

## MVP Scope

- Go module with `cmd/agentbridge`.
- Cobra commands: `init`, `providers`, `ask`, `run`, `sessions`, `usage`.
- Workflow schema and sample workflow.
- Session artifact creation.
- Provider adapter contracts and configurable CLI templates.
- Git status/diff capture without destructive commands.
- Local usage estimate tracking.
- Repository guidance, docs, examples, and project-local skills.

## Non-Goals

- Cloud sync.
- Team accounts.
- Exact subscription quota tracking.
- Provider marketplace or plugin ecosystem.
- Full automation without user review.

## Open Questions

- Which provider should be implemented first for the smallest end-to-end proof?
- What minimum test suite should guard provider adapter behavior?
- What install path should be recommended for the first public release?
- Should interactive Bubble Tea flows be added after the command-first MVP is exercised?
