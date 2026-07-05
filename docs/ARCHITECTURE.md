# Architecture

## Purpose

This document defines the Go-first MVP architecture for AgentBridge.

## Current Assumptions

- The application is a Go CLI.
- Cobra provides CLI commands.
- Bubble Tea may be added for richer interactive flows when useful.
- Lip Gloss may be used for terminal styling when needed.
- `os/exec` is wrapped by an internal runner for provider CLI invocation.
- goccy/go-yaml parses workflow files.
- Filesystem-based JSON and Markdown storage is the MVP session model.
- modernc.org/sqlite is reserved for later use only if persistent DB storage becomes necessary.
- The Go standard testing package is used for tests.
- Git CLI integration will capture checkpoints and diffs.

## MVP Scope

- Core domain remains provider-agnostic.
- Provider adapters isolate Claude Code, OpenAI Codex, Gemini CLI, and future providers.
- Workflow engine parses validated YAML and coordinates step execution.
- Session context builder writes markdown and JSON artifacts.
- Usage tracker separates provider-reported data from local estimates.
- Git safety service inspects status and captures diffs without destructive defaults.
- Cobra commands expose `init`, `providers`, `dry-run`, `smoke-test`, `ask`, `run`, `sessions`, and `usage`.

## Package Layout

- `cmd/agentbridge`: executable entrypoint.
- `internal/cli`: Cobra command wiring.
- `internal/config`: `.agentbridge/config.json` defaults and workspace paths.
- `internal/providers`: provider adapter interface, CLI adapter, and provider definitions.
- `internal/runner`: `os/exec` process runner.
- `internal/workflow`: workflow YAML parsing and validation.
- `internal/session`: session folders and normalized artifacts.
- `internal/usage`: local usage estimate tracking.
- `internal/gitutil`: non-destructive git status and diff capture.
- `internal/tui`: terminal UI helpers and future Bubble Tea integration point.

## Non-Goals

- A hosted control plane.
- Provider SDK integration in the main flow.
- Complex plugin loading before stable adapter contracts exist.
- Automatic destructive git repair.

## Open Questions

- How should long-running provider processes be cancelled across platforms?
- How much provider stdout/stderr should be retained by default?
- Which provider command templates should be refined after real CLI compatibility testing?
