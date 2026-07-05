---
name: provider-adapter
description: Use when working on Claude Code, OpenAI Codex, Gemini CLI, future provider integrations, provider command execution, auth assumptions, capabilities, errors, or timeouts.
---

# Provider Adapter

## Core Rule

Keep every provider-specific behavior behind an adapter. The core workflow engine should ask for capabilities, invoke a normalized operation, and receive a normalized result without knowing Claude, Codex, or Gemini command details.

## Adapter Responsibilities

- Discover whether the provider CLI is installed and available on `PATH`.
- Report version and basic capability information when the CLI exposes it safely.
- Assume subscription CLI login for the main flow.
- Keep API-key and SDK paths optional and isolated behind separate adapter configuration.
- Invoke external CLIs with explicit working directory, timeout, cancellation, and redacted environment handling.
- Capture stdout, stderr, exit code, duration, and diagnostic metadata.
- Convert provider output into normalized markdown and JSON artifacts.

## Error Handling

Handle these as first-class outcomes:

- CLI not installed.
- CLI installed but not authenticated.
- Requested model or mode unsupported.
- Provider reports rate, quota, or subscription limits.
- Process timeout or cancellation.
- Nonzero exit code.
- Output parse failure.
- Empty or partial output.

Never hide raw provider failures. Summarize them for the user and store redacted diagnostics locally.

## Capability Modeling

Model capabilities explicitly instead of relying on provider names:

- Interactive vs non-interactive execution.
- Prompt via argument, stdin, file, or session resume.
- Model selection support.
- Working directory support.
- JSON or structured output support.
- Session resume or continuation support.
- Diff generation support.

## Output Expected

Produce one or more of:

- Adapter contract notes or interface changes.
- Provider capability matrix updates.
- Invocation and timeout behavior.
- Normalized failure mapping.
- Docs updates for `docs/PROVIDERS.md` or `docs/ARCHITECTURE.md`.

## Common Mistakes

- Calling provider CLIs directly from workflow orchestration code.
- Requiring API tokens for the default flow.
- Parsing provider output as if it were stable structured data when it is plain terminal text.
- Logging prompts, secrets, environment variables, or private file contents unnecessarily.
