# AgentBridge Agent Instructions

## Project Identity

- Name: AgentBridge
- Description: Local multi-provider AI agent workflow orchestrator for handing off coding tasks between Claude Code, OpenAI Codex, and Gemini CLI.
- Primary users: Developers who already use CLI coding agents and want one workflow/session layer.

## Core Product Rules

- Default auth mode is subscription CLI login, not API keys.
- Never require OpenAI, Anthropic, or Gemini API tokens for the main flow.
- API-key and provider SDK support may be added later, but it must stay isolated behind provider adapter interfaces.
- Never store secrets in the repository, logs, session files, examples, templates, or generated artifacts.
- Always preserve session context between providers using normalized markdown and JSON files.
- Keep provider-specific behavior behind provider adapter interfaces.
- Keep the tool local-first and privacy-conscious.
- Do not add a background cloud service by default.
- Keep public GitHub quality: readable docs, clean architecture, safe defaults, and examples that avoid unsupported claims.

## Planned Tech Stack

- Go CLI application
- Cobra for CLI commands
- Bubble Tea for interactive TUI flows where useful
- Lip Gloss for terminal styling when needed
- goccy/go-yaml for workflow files
- Filesystem-based JSON and Markdown session storage for the MVP
- modernc.org/sqlite only if persistent DB storage becomes necessary later
- `os/exec` or a small internal process runner for invoking external CLIs
- Go standard testing package for tests
- Git CLI integration for diffs and checkpoints

## Architecture Guidance

- Keep the core domain independent from provider implementations.
- Use interfaces for ProviderAdapter, SessionStore, WorkflowEngine, UsageTracker, and ContextBuilder.
- Avoid hard-coding Claude, Codex, or Gemini behavior outside provider adapters.
- Prefer small, testable services with explicit inputs and outputs.
- Treat CLI output as unreliable text. Parse defensively, keep fallback behavior, and capture redacted diagnostic logs.
- Make every workflow step produce normalized artifacts:
  - `summary.md`
  - `handoff-context.md`
  - `provider-result.json`
  - `changed-files.txt`
  - `git-diff.patch` when applicable

## Development Workflow

- Plan before coding.
- Make small commits or checkpoints once this becomes a git repository.
- When implementation begins, run formatting, build, and tests before claiming work is complete.
- Update docs whenever behavior changes.
- If a requirement is unclear, write assumptions into docs instead of silently guessing.
- Keep examples runnable in spirit, but never embed real secrets, account identifiers, or private repository details.

## Project-Local Skills

Use the skills under `.agents/skills/` when future tasks touch their area:

- `product-architecture`: product scope, MVP boundaries, roadmap, public positioning.
- `provider-adapter`: Claude Code, Codex CLI, Gemini CLI, and future provider integration.
- `workflow-engine`: workflow file parsing, step execution, retries, routing, normalization.
- `session-context`: summaries, handoff context, decisions, changed files, context compaction.
- `cli-tui`: Cobra, Bubble Tea, Lip Gloss terminal UX and interactive flows.
- `usage-tracking`: local usage estimates and official provider-reported usage boundaries.
- `git-safety`: checkpoints, diffs, branch/worktree safety, destructive command protections.
- `public-release`: README, docs, examples, install guidance, security/privacy claims.

## Do-Not Rules

- Do not build a cloud SaaS first.
- Do not couple the MVP to a paid API.
- Do not invent official provider quota APIs unless documented by the provider.
- Do not claim exact remaining subscription usage if the provider CLI does not expose it.
- Do not auto-run destructive commands.
- Do not execute provider CLIs outside explicit user commands or implementation tests.
- Do not add telemetry, uploads, or cloud sync without an explicit design and opt-in model.
